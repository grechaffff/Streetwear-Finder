package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/streetfinder/app/internal/middleware"
	"github.com/streetfinder/app/internal/repository"
)

// FeedHandler отдаёт публичную ленту находок и позволяет автору скрыть свою
// запись. Лента обезличена (см. QueryRepository.ListFeed) — возвращаются те же
// поля, что и в истории, но без user_id, поэтому фронт переиспользует
// mapApiQueryToResult и экран результата без изменений.
type FeedHandler struct {
	queries *repository.QueryRepository
	bot     *BotHandler // для уведомлений автору о лайке (может быть nil в тестах)
}

func NewFeedHandler(queries *repository.QueryRepository, bot *BotHandler) *FeedHandler {
	return &FeedHandler{queries: queries, bot: bot}
}

func (h *FeedHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)

	limit := 24
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	items, err := h.queries.ListFeed(r.Context(), userID, limit, offset)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// Like / Unlike — лайк находки в ленте. id — это query_id находки.
func (h *FeedHandler) Like(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	inserted, err := h.queries.Like(r.Context(), id, userID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)

	// Уведомляем автора только о новом лайке (не о повторном) и не о своём же.
	// В фоне, чтобы не задерживать ответ.
	if inserted && h.bot != nil {
		go h.notifyAuthorOfLike(id, userID)
	}
}

func (h *FeedHandler) notifyAuthorOfLike(queryID, likerUserID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tgID, authorID, brand, err := h.queries.AuthorForNotify(ctx, queryID)
	if err != nil || tgID == 0 || authorID == likerUserID {
		return
	}
	h.bot.NotifyLike(tgID, brand)
}

func (h *FeedHandler) Unlike(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := h.queries.Unlike(r.Context(), id, userID); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Hide убирает собственное фото юзера из публичной ленты.
func (h *FeedHandler) Hide(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.queries.HideFromFeed(r.Context(), id, userID); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
