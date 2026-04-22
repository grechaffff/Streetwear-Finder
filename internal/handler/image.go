package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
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
}

func NewImageHandler(queries *repository.QueryRepository, users *repository.UserRepository, vision *service.VisionService, s3 *storage.S3Client) *ImageHandler {
	return &ImageHandler{queries: queries, users: users, vision: vision, s3: s3}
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

	// 3. Создаём запись со статусом processing
	q, err := h.queries.Create(r.Context(), userID, "pending")
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := h.queries.SetProcessing(r.Context(), q.ID); err != nil {
		log.Printf("set processing query %d: %v", q.ID, err)
	}

	// 4. Загружаем в MinIO в контексте запроса (пока он ещё жив)
	imageURL := fmt.Sprintf("local://query-%d.jpg", q.ID) // fallback если S3 недоступен
	if h.s3 != nil {
		key := fmt.Sprintf("images/%d/%d.jpg", userID, q.ID)
		url, err := h.s3.Upload(r.Context(), key, processed.Data, processed.MIMEType)
		if err != nil {
			log.Printf("s3 upload query %d: %v", q.ID, err)
		} else {
			imageURL = url
		}
	}
	if err := h.queries.UpdateImageURL(r.Context(), q.ID, imageURL); err != nil {
		log.Printf("update image_url query %d: %v", q.ID, err)
	}

	// 5. Запускаем Vision в горутине — запрос возвращается сразу
	go h.runVision(q.ID, userID, processed)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]any{
		"query_id": q.ID,
		"status":   "processing",
	})
}

// runVision calls Claude Vision (two-stage CoT) and saves the result.
// If confidence < 50, automatically runs a style-focused second request.
func (h *ImageHandler) runVision(queryID, userID int64, img *service.ProcessedImage) {
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()

	start := time.Now()
	result, err := h.vision.Analyze(ctx, img.Data, img.MIMEType)
	if err != nil {
		log.Printf("vision error query %d: %v", queryID, err)
		h.queries.SetFailed(ctx, queryID)
		return
	}

	if result.ConfidenceScore < 50 {
		log.Printf("query %d: low confidence (%d), running style fallback", queryID, result.ConfidenceScore)
		sr, err := h.vision.AnalyzeStyle(ctx, result.Details)
		if err != nil {
			log.Printf("style fallback query %d: %v", queryID, err)
		} else {
			if len(sr.SearchQueries) > 0 {
				result.SearchQueries = sr.SearchQueries
			}
			if len(sr.SimilarBrands) > 0 {
				result.SimilarBrands = sr.SimilarBrands
			}
			if len(sr.BestMarketplaces) > 0 {
				result.BestMarketplaces = sr.BestMarketplaces
			}
			if sr.StyleDescription != "" {
				result.Details = result.Details + " " + sr.StyleDescription
			}
		}
	}

	ms := int(time.Since(start).Milliseconds())
	if err := h.queries.UpdateResult(ctx, queryID, result, ms); err != nil {
		log.Printf("save result query %d: %v", queryID, err)
		h.queries.SetFailed(ctx, queryID)
		return
	}

	if err := h.users.IncrementQueryCount(ctx, userID); err != nil {
		log.Printf("increment query count user %d: %v", userID, err)
	}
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
