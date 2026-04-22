package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/streetfinder/app/internal/pkg/telegram"
	"github.com/streetfinder/app/internal/repository"
)

type AuthHandler struct {
	users     *repository.UserRepository
	botToken  string
	jwtSecret string
}

func NewAuthHandler(users *repository.UserRepository, botToken, jwtSecret string) *AuthHandler {
	return &AuthHandler{users: users, botToken: botToken, jwtSecret: jwtSecret}
}

type telegramAuthRequest struct {
	InitData string `json:"init_data"`
}

type authResponse struct {
	Token string `json:"token"`
	User  any    `json:"user"`
}

// DevAuth — токен без Telegram, только когда BOT_TOKEN == "test_token"
func (h *AuthHandler) DevAuth(w http.ResponseWriter, r *http.Request) {
	if h.botToken != "test_token" {
		http.Error(w, "not available", http.StatusForbidden)
		return
	}

	user, err := h.users.Upsert(r.Context(), 999999, "dev_user", "Dev")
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authResponse{Token: signed, User: user})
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

	user, err := h.users.Upsert(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName)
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authResponse{Token: signed, User: user})
}
