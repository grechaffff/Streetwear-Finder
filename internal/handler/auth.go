package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/streetfinder/app/internal/pkg/telegram"
	"github.com/streetfinder/app/internal/repository"
)

type AuthHandler struct {
	users      *repository.UserRepository
	rdb        *redis.Client
	botToken   string
	jwtSecret  string
	dailyLimit int // 0 = лимит отключён, фронт не показывает счётчик
}

func NewAuthHandler(users *repository.UserRepository, rdb *redis.Client, botToken, jwtSecret string, dailyLimit int) *AuthHandler {
	return &AuthHandler{
		users:      users,
		rdb:        rdb,
		botToken:   botToken,
		jwtSecret:  jwtSecret,
		dailyLimit: dailyLimit,
	}
}

func (h *AuthHandler) todayCount(userID int64) int {
	key := fmt.Sprintf("ratelimit:%d:%s", userID, time.Now().Format("2006-01-02"))
	n, _ := h.rdb.Get(context.Background(), key).Int()
	return n
}

type telegramAuthRequest struct {
	InitData string `json:"init_data"`
}

type authResponse struct {
	Token            string `json:"token"`
	User             any    `json:"user"`
	DailyQueryLimit  int    `json:"daily_query_limit"` // 0 = лимит отключён
}

// DevAuth — токен без Telegram, только когда BOT_TOKEN == "test_token"
func (h *AuthHandler) DevAuth(w http.ResponseWriter, r *http.Request) {
	if h.botToken != "test_token" {
		http.Error(w, "not available", http.StatusForbidden)
		return
	}

	user, err := h.users.Upsert(r.Context(), 999999, "dev_user", "Dev", "dev")
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	user.QueriesToday = h.todayCount(user.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authResponse{Token: signed, User: user, DailyQueryLimit: h.dailyLimit})
}

func (h *AuthHandler) TelegramAuth(w http.ResponseWriter, r *http.Request) {
	var req telegramAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	initData, err := telegram.ValidateInitData(req.InitData, h.botToken)
	if err != nil {
		http.Error(w, "invalid telegram data: "+err.Error(), http.StatusUnauthorized)
		return
	}

	source := initData.StartParam
	if source == "" {
		source = "organic"
	}
	user, err := h.users.Upsert(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, source)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	user.QueriesToday = h.todayCount(user.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authResponse{Token: signed, User: user, DailyQueryLimit: h.dailyLimit})
}
