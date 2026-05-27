package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/streetfinder/app/internal/middleware"
	"github.com/streetfinder/app/internal/model"
	"github.com/streetfinder/app/internal/repository"
)

type FeedbackHandler struct {
	feedback *repository.FeedbackRepository
	metrics  *repository.MetricsRepository
}

func NewFeedbackHandler(f *repository.FeedbackRepository, m *repository.MetricsRepository) *FeedbackHandler {
	return &FeedbackHandler{feedback: f, metrics: m}
}

type feedbackRequest struct {
	QueryID   int64  `json:"query_id"`
	Verdict   string `json:"verdict"`
	RealBrand string `json:"real_brand"`
}

func (h *FeedbackHandler) Submit(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)

	var req feedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.QueryID == 0 || req.Verdict == "" {
		http.Error(w, "query_id and verdict required", http.StatusBadRequest)
		return
	}

	verdict := model.Verdict(req.Verdict)
	if verdict != model.VerdictCorrect && verdict != model.VerdictWrong && verdict != model.VerdictUnknown {
		http.Error(w, "verdict must be correct/wrong/unknown", http.StatusBadRequest)
		return
	}

	realBrand := strings.TrimSpace(req.RealBrand)
	if len(realBrand) > 255 {
		realBrand = realBrand[:255]
	}

	if err := h.feedback.Upsert(r.Context(), req.QueryID, userID, verdict, realBrand); err != nil {
		log.Printf("save feedback query=%d user=%d: %v", req.QueryID, userID, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Параллельно пишем в общую таблицу метрик — для аналитики не надо джойнить две таблицы.
	if h.metrics != nil {
		meta := map[string]any{"verdict": string(verdict)}
		if realBrand != "" {
			meta["real_brand"] = realBrand
		}
		qid := req.QueryID
		if err := h.metrics.LogEvent(r.Context(), &userID, "feedback_submit", string(verdict), &qid, meta); err != nil {
			log.Printf("log feedback metric: %v", err)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
