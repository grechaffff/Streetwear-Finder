package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/streetfinder/app/internal/middleware"
	"github.com/streetfinder/app/internal/service"
)

// Pack — пакет распознаваний, покупаемый за Telegram Stars (XTR).
type Pack struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Credits int    `json:"credits"`
	Stars   int    `json:"stars"`
}

// Packs — витрина паков. Цены в звёздах; чем больше пак, тем дешевле за штуку.
// Меняется только здесь — фронт берёт список из /billing/balance.
var Packs = []Pack{
	{ID: "s", Title: "10 распознаваний", Credits: 10, Stars: 49},
	{ID: "m", Title: "30 распознаваний", Credits: 30, Stars: 119},
	{ID: "l", Title: "100 распознаваний", Credits: 100, Stars: 299},
}

func packByID(id string) (Pack, bool) {
	for _, p := range Packs {
		if p.ID == id {
			return p, true
		}
	}
	return Pack{}, false
}

type BillingHandler struct {
	botToken string
	meter    *service.MeterService
	secure   bool // продажа разрешена только при защищённом webhook (есть секрет)
}

func NewBillingHandler(botToken string, secure bool, meter *service.MeterService) *BillingHandler {
	return &BillingHandler{botToken: botToken, meter: meter, secure: secure}
}

// Balance — сколько бесплатных распознаваний осталось сегодня, лимит, кредиты и
// витрина паков. Фронт рисует счётчик и экран покупки из одного ответа.
func (h *BillingHandler) Balance(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r)
	freeRemaining, freeLimit, credits, err := h.meter.Balance(r.Context(), userID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"free_remaining": freeRemaining,
		"free_limit":     freeLimit,
		"credits":        credits,
		"packs":          Packs,
	})
}

// CreateInvoice создаёт ссылку на оплату пака звёздами и отдаёт её фронту,
// который открывает нативное окно через Telegram.WebApp.openInvoice.
func (h *BillingHandler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	// Не продаём, если webhook не защищён секретом — иначе мы не сможем
	// безопасно начислить кредиты после оплаты (поддельные платёжные апдейты).
	if !h.secure {
		http.Error(w, "billing temporarily unavailable", http.StatusServiceUnavailable)
		return
	}

	userID, _ := middleware.GetUserID(r)

	var req struct {
		PackID string `json:"pack_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	pack, ok := packByID(req.PackID)
	if !ok {
		http.Error(w, "unknown pack", http.StatusBadRequest)
		return
	}

	link, err := createStarInvoiceLink(h.botToken, userID, pack)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"invoice_link": link})
}

// createStarInvoiceLink вызывает Bot API createInvoiceLink с currency=XTR
// (Telegram Stars). provider_token для звёзд пустой. В payload кладём
// "<userID>:<packID>" — по нему начисляем кредиты в webhook после оплаты.
func createStarInvoiceLink(botToken string, userID int64, pack Pack) (string, error) {
	payload := fmt.Sprintf("%d:%s", userID, pack.ID)
	// Для оплаты звёздами (XTR) provider_token НЕ передаётся вовсе — пустая
	// строка вызывает PROVIDER_ACCOUNT_INVALID на чекауте.
	body, _ := json.Marshal(map[string]any{
		"title":       pack.Title,
		"description": "Пакет распознаваний брендов в Streetwear Finder",
		"payload":     payload,
		"currency":    "XTR",
		"prices": []map[string]any{
			{"label": pack.Title, "amount": pack.Stars},
		},
	})

	url := fmt.Sprintf("https://api.telegram.org/bot%s/createInvoiceLink", botToken)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res struct {
		OK          bool   `json:"ok"`
		Result      string `json:"result"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}
	if !res.OK {
		return "", fmt.Errorf("createInvoiceLink failed: %s", res.Description)
	}
	return res.Result, nil
}
