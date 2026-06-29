package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/streetfinder/app/internal/middleware"
	"github.com/streetfinder/app/internal/pkg/storage"
	"github.com/streetfinder/app/internal/repository"
	"github.com/streetfinder/app/internal/service"
)

type ImageHandler struct {
	queries *repository.QueryRepository
	users   *repository.UserRepository
	vision  *service.VisionService
	s3      *storage.S3Client
	hub     *service.EventHub
	meter   *service.MeterService
}

func NewImageHandler(queries *repository.QueryRepository, users *repository.UserRepository, vision *service.VisionService, s3 *storage.S3Client, hub *service.EventHub, meter *service.MeterService) *ImageHandler {
	return &ImageHandler{queries: queries, users: users, vision: vision, s3: s3, hub: hub, meter: meter}
}

func (h *ImageHandler) Analyze(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)

	// 1. Читаем файл из multipart (лимит 5MB)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		http.Error(w, "file too large (max 5MB)", http.StatusRequestEntityTooLarge)
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "image field is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, 5<<20))
	if err != nil {
		http.Error(w, "failed to read image", http.StatusInternalServerError)
		return
	}

	// 2. Валидация формата по magic bytes + сжатие/ресайз
	processed, err := service.ProcessImage(raw)
	if err != nil {
		http.Error(w, "invalid image: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 2.5 Резервируем слот: бесплатный дневной → кредит. Если ничего нет —
	// 429 с маркером quota_exhausted, фронт показывает экран покупки. Слот
	// вернётся в runVision, если бренд не распознан (за промах не списываем).
	meterKind, ok, err := h.meter.Reserve(r.Context(), userID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]any{"error": "quota_exhausted"})
		return
	}

	// 3. Создаём запись со статусом processing
	q, err := h.queries.Create(r.Context(), userID, "pending")
	if err != nil {
		h.meter.RefundSystem(r.Context(), userID, meterKind) // Vision не запускали — вернём всё
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := h.queries.SetProcessing(r.Context(), q.ID); err != nil {
		log.Printf("set processing query %d: %v", q.ID, err)
	}

	// 4. Загружаем в MinIO — используем независимый контекст, не привязанный к HTTP запросу
	imageURL := fmt.Sprintf("local://query-%d.jpg", q.ID)
	if h.s3 != nil {
		uploadCtx, uploadCancel := context.WithTimeout(context.Background(), 30*time.Second)
		key := fmt.Sprintf("images/%d/%d.jpg", userID, q.ID)
		log.Printf("s3 uploading query %d key=%s", q.ID, key)
		url, err := h.s3.Upload(uploadCtx, key, processed.Data, processed.MIMEType)
		uploadCancel()
		if err != nil {
			log.Printf("s3 upload query %d FAILED: %v", q.ID, err)
		} else {
			log.Printf("s3 upload query %d OK: %s", q.ID, url)
			imageURL = url
		}
	} else {
		log.Printf("s3 client is nil, skipping upload for query %d", q.ID)
	}
	updateCtx, updateCancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := h.queries.UpdateImageURL(updateCtx, q.ID, imageURL); err != nil {
		log.Printf("update image_url query %d: %v", q.ID, err)
	}
	updateCancel()

	// 5. Запускаем Vision в горутине — запрос возвращается сразу
	go h.runVision(q.ID, userID, processed, meterKind)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]any{
		"query_id": q.ID,
		"status":   "processing",
	})
}

// runVision calls Claude Vision and saves the result.
// If confidence < 50, automatically runs a style-focused second request.
func (h *ImageHandler) runVision(queryID, userID int64, img *service.ProcessedImage, meterKind service.ReserveKind) {
	// 60с покрывает Sonnet (10-15с) + retry (10-15с) + style fallback (3-6с)
	// с большим запасом. 180с было fail-slow — зависшие горутины копились.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// refundMiss — возврат за «промах» распознавания (низкая уверенность):
	// возвращается только платный кредит, бесплатный слот тратится в любом случае.
	refundMiss := func() {
		rctx, rcancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer rcancel()
		h.meter.Refund(rctx, userID, meterKind)
	}

	// refundSystem — возврат при системном сбое (Vision/БД упали): возвращаем
	// и бесплатный слот тоже, за наш сбой попытку не списываем.
	refundSystem := func() {
		rctx, rcancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer rcancel()
		h.meter.RefundSystem(rctx, userID, meterKind)
	}

	// markFailed — отдельный короткий ctx для записи статуса в БД на случай
	// когда основной ctx уже expired (Vision таймаутнул). Иначе SetFailed
	// тоже отвалится и query останется в processing навсегда.
	markFailed := func() {
		refundSystem()
		h.publish(queryID, service.StreamEvent{Phase: "failed"})
		dbCtx, dbCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer dbCancel()
		if err := h.queries.SetFailed(dbCtx, queryID); err != nil {
			log.Printf("mark failed query %d: %v", queryID, err)
		}
	}

	h.publish(queryID, service.StreamEvent{Phase: "analyzing"})

	start := time.Now()
	result, err := h.vision.Analyze(ctx, img.Data, img.MIMEType)
	if err != nil {
		log.Printf("vision error query %d: %v", queryID, err)
		markFailed()
		return
	}

	// Первый проход прошёл — даём фронту знать что бренд (или его отсутствие)
	// уже известен. Юзер видит "Stussy detected" пока идут retry/style fallback.
	h.publish(queryID, service.StreamEvent{
		Phase:           "first_brand",
		Brand:           result.Brand,
		BrandHypothesis: result.BrandHypothesis,
		ConfidenceScore: result.ConfidenceScore,
	})

	// Two-shot retry на Opus 4.7: пограничная уверенность (30 ≤ score < 60) —
	// есть шанс что Sonnet упустил бирку/нашивку. Шлём Opus с brand-focus
	// промптом, он сильнее на мелких маркерах.
	//
	// SKIP, если бренд уже в нашем каталоге и conf ≥ 50 — Sonnet нашёл
	// знакомый бренд достаточно уверенно, второй проход статистически не
	// улучшит и только потратит 10-15с + Opus-токены.
	if result.ConfidenceScore >= 30 && result.ConfidenceScore < 60 {
		if service.IsInCatalog(result.Brand) && result.ConfidenceScore >= 50 {
			log.Printf("query %d: borderline (%d) but %q is in catalog, skipping Opus retry",
				queryID, result.ConfidenceScore, result.Brand)
		} else {
			log.Printf("query %d: borderline confidence (%d), running Opus brand-focus retry", queryID, result.ConfidenceScore)
			h.publish(queryID, service.StreamEvent{Phase: "refining"})
			retry, err := h.vision.AnalyzeBrandFocus(ctx, img.Data, img.MIMEType)
			if err != nil {
				log.Printf("brand-focus retry query %d failed (non-fatal): %v", queryID, err)
			} else if retry.ConfidenceScore > result.ConfidenceScore {
				log.Printf("query %d: Opus improved confidence %d -> %d, using retry result",
					queryID, result.ConfidenceScore, retry.ConfidenceScore)
				result = retry
			} else {
				log.Printf("query %d: Opus confidence %d not better than %d, keeping original",
					queryID, retry.ConfidenceScore, result.ConfidenceScore)
			}
		}
	}

	if result.ConfidenceScore < 50 {
		h.publish(queryID, service.StreamEvent{Phase: "refining"})
		log.Printf("query %d: low confidence (%d), running style fallback", queryID, result.ConfidenceScore)
		sr, err := h.vision.AnalyzeStyle(ctx, result.Details)
		if err != nil {
			log.Printf("style fallback query %d: %v", queryID, err)
		} else {
			if len(sr.StyleQueriesRU) > 0 {
				result.StyleQueriesRU = sr.StyleQueriesRU
			}
			if sr.PriceDupeRub != "" {
				result.PriceDupeRub = sr.PriceDupeRub
			}
			if len(sr.ShopsDupe) > 0 {
				result.ShopsDupe = sr.ShopsDupe
			}
			if len(sr.SimilarBrands) > 0 {
				result.SimilarBrands = sr.SimilarBrands
			}
			if sr.StyleDescription != "" {
				result.Details = result.Details + " " + sr.StyleDescription
			}
		}
	}

	// Магазины, цены, маркет — из статического каталога, а не от модели.
	// Делается после всех Vision-вызовов и до BackfillLegacy, чтобы legacy-поля
	// тоже подтянули корректные shops/price.
	service.EnrichResult(result)
	result.BackfillLegacy()

	ms := int(time.Since(start).Milliseconds())
	// Финальные записи в БД — независимый ctx, чтобы даже если основной
	// ctx у самого края таймаута (60с), результат не потерялся.
	dbCtx, dbCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer dbCancel()
	if err := h.queries.UpdateResult(dbCtx, queryID, result, ms); err != nil {
		log.Printf("save result query %d: %v", queryID, err)
		markFailed()
		return
	}

	// Бренд не определён уверенно (низкая уверенность / unknown) — это «промах».
	// Возвращаем только платный кредит (бесплатная попытка тратится в любом
	// случае). Результат всё равно сохранён и показан (low-confidence экран).
	brand := strings.TrimSpace(strings.ToLower(result.Brand))
	recognized := result.ConfidenceScore >= 50 &&
		brand != "" && brand != "unknown" && brand != "неизвестный бренд"
	if !recognized {
		refundMiss()
	}

	if err := h.users.IncrementQueryCount(dbCtx, userID); err != nil {
		log.Printf("increment query count user %d: %v", userID, err)
	}

	h.publish(queryID, service.StreamEvent{
		Phase:           "done",
		Brand:           result.Brand,
		BrandHypothesis: result.BrandHypothesis,
		ConfidenceScore: result.ConfidenceScore,
	})
}

// publish — обёртка вокруг hub.Publish, безопасная если hub == nil
// (бот-flow или тесты без HTTP-сервера).
func (h *ImageHandler) publish(queryID int64, ev service.StreamEvent) {
	if h.hub == nil {
		return
	}
	h.hub.Publish(queryID, ev)
}

func (h *ImageHandler) GetResult(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	q, err := h.queries.GetByID(r.Context(), id, userID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(q)
}

// Stream отдаёт фазовые события обработки фото через Server-Sent Events.
// Фронт открывает EventSource сразу после POST /image/analyze и видит:
//   - "analyzing" (старт)
//   - "first_brand" + brand/conf (через 5-8с — основной win UX)
//   - "refining"  (опционально, если был Opus retry или style fallback)
//   - "done" (фронт делает финальный GET /image/{id}/result)
//   - "failed" (обработка упала)
//
// Авторизация через ?token=JWT в URL — EventSource не умеет посылать
// кастомные заголовки. Auth-middleware разбирает оба варианта.
//
// Race-safety: сначала подписываемся на hub (чтобы поймать любые будущие
// события), потом читаем DB. Если query уже done — синтетический done в
// fall-through, иначе ждём live-события.
func (h *ImageHandler) Stream(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	q, err := h.queries.GetByID(r.Context(), id, userID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // nginx: не буферизовать
	w.WriteHeader(http.StatusOK)

	sendEvent := func(ev service.StreamEvent) {
		data, err := json.Marshal(ev)
		if err != nil {
			return
		}
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	// 1. Подписываемся до проверки статуса, чтобы не пропустить событие.
	// Hub отдаёт ещё и lastEv — последнее опубликованное событие для этого
	// queryID (если runVision уже успел что-то опубликовать до подключения).
	var ch chan service.StreamEvent
	var lastEv *service.StreamEvent
	if h.hub != nil {
		ch, lastEv = h.hub.Subscribe(id)
		defer h.hub.Unsubscribe(id, ch)
	}

	// 2. Если запрос уже завершён к моменту подключения — сразу шлём done/failed.
	if q.Status == "done" {
		sendEvent(service.StreamEvent{Phase: "done"})
		return
	}
	if q.Status == "failed" {
		sendEvent(service.StreamEvent{Phase: "failed"})
		return
	}

	// 3. Начальный ивент. Если runVision уже публиковал что-то (например
	// first_brand за 50мс до подключения) — отдаём это сразу, чтобы клиент
	// не видел пустой analyzing вместо актуального бренда. Иначе analyzing.
	if lastEv != nil {
		sendEvent(*lastEv)
	} else {
		sendEvent(service.StreamEvent{Phase: "analyzing"})
	}

	if ch == nil {
		// Hub не инициализирован (не должно случиться в проде) — выходим.
		return
	}

	// SSE heartbeat: каждые 15с шлём comment-line, чтобы прокси (nginx с
	// proxy_read_timeout 60s) не убил idle-коннект во время долгого Vision.
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case ev := <-ch:
			sendEvent(ev)
			if ev.Phase == "done" || ev.Phase == "failed" {
				return
			}
		case <-heartbeat.C:
			// ":" в начале строки — SSE comment, фронт его игнорирует.
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

