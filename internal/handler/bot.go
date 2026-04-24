package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type BotHandler struct {
	botToken string
	appURL   string
}

func NewBotHandler(botToken, appURL string) *BotHandler {
	return &BotHandler{botToken: botToken, appURL: appURL}
}

// SetWebhook регистрирует webhook в Telegram при старте сервера.
func (h *BotHandler) SetWebhook(webhookURL string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/setWebhook", h.botToken)
	body, _ := json.Marshal(map[string]string{"url": webhookURL})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var result struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	if !result.OK {
		return fmt.Errorf("setWebhook failed: %s", result.Description)
	}
	log.Printf("telegram webhook set: %s", webhookURL)
	return nil
}

// tgUpdate — минимальная структура входящего update от Telegram.
type tgUpdate struct {
	UpdateID int `json:"update_id"`
	Message  *struct {
		MessageID int `json:"message_id"`
		From      struct {
			ID int64 `json:"id"`
		} `json:"from"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

func (h *BotHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	var upd tgUpdate
	if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if upd.Message == nil {
		w.WriteHeader(http.StatusOK)
		return
	}

	if upd.Message.Text == "/start" {
		h.sendWelcome(upd.Message.Chat.ID)
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BotHandler) sendWelcome(chatID int64) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", h.botToken)

	payload := map[string]any{
		"chat_id":    chatID,
		"parse_mode": "HTML",
		"text": "👕 <b>Streetwear Finder</b>\n\n" +
			"Сфотографируй вещь — узнай бренд за 20 секунд.\n" +
			"Находим похожие модели на Grailed, StockX, GOAT и других маркетплейсах.\n\n" +
			"<i>15 бесплатных запросов в день.</i>",
		"reply_markup": map[string]any{
			"inline_keyboard": [][]map[string]any{
				{
					{
						"text":    "🔍 Открыть Streetwear Finder",
						"web_app": map[string]string{"url": h.appURL},
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("sendWelcome error: %v", err)
		return
	}
	defer resp.Body.Close()
}
