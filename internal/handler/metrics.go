package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/streetfinder/app/internal/middleware"
	"github.com/streetfinder/app/internal/repository"
)

type MetricsHandler struct {
	metrics *repository.MetricsRepository
}

func NewMetricsHandler(m *repository.MetricsRepository) *MetricsHandler {
	return &MetricsHandler{metrics: m}
}

type metricEventRequest struct {
	Event   string         `json:"event"`
	Target  string         `json:"target"`
	QueryID *int64         `json:"query_id,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
}

// Log — событийный эндпоинт. Запись метрик НЕ ДОЛЖНА блокировать юзера: даже
// если БД отвалилась, юзеру мы возвращаем 204 (он этого ивента не ждёт).
func (h *MetricsHandler) Log(w http.ResponseWriter, r *http.Request) {
	userID, hasUser := middleware.GetUserID(r)

	var req metricEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.Event == "" || len(req.Event) > 64 {
		http.Error(w, "event required (1..64 chars)", http.StatusBadRequest)
		return
	}
	if len(req.Target) > 128 {
		req.Target = req.Target[:128]
	}

	var uid *int64
	if hasUser {
		uid = &userID
	}
	if err := h.metrics.LogEvent(r.Context(), uid, req.Event, req.Target, req.QueryID, req.Meta); err != nil {
		log.Printf("log event %s: %v", req.Event, err)
	}

	w.WriteHeader(http.StatusNoContent)
}
