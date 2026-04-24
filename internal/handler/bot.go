package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/streetfinder/app/internal/repository"
)

type BotHandler struct {
	botToken  string
	appURL    string
	ownerID   int64
	stats     *repository.StatsRepository
	startTime time.Time
}

func NewBotHandler(botToken, appURL string, ownerID int64, stats *repository.StatsRepository) *BotHandler {
	return &BotHandler{
		botToken:  botToken,
		appURL:    appURL,
		ownerID:   ownerID,
		stats:     stats,
		startTime: time.Now(),
	}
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

// NotifyStartup отправляет владельцу алерт о старте сервера.
func (h *BotHandler) NotifyStartup() {
	if h.ownerID == 0 {
		return
	}
	h.sendMessage(h.ownerID, "🟢 <b>Streetwear Finder запущен</b>\nСервер поднялся и принимает запросы.")
}

// NotifyShutdown отправляет владельцу алерт об остановке сервера.
func (h *BotHandler) NotifyShutdown() {
	if h.ownerID == 0 {
		return
	}
	h.sendMessage(h.ownerID, "🔴 <b>Streetwear Finder остановлен</b>\nСервер получил сигнал завершения.")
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

	switch upd.Message.Text {
	case "/start":
		h.sendWelcome(upd.Message.Chat.ID)
	case "/stats":
		if h.ownerID != 0 && upd.Message.From.ID != h.ownerID {
			h.sendMessage(upd.Message.Chat.ID, "⛔ Команда доступна только администратору.")
		} else {
			h.sendStats(upd.Message.Chat.ID)
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BotHandler) sendStats(chatID int64) {
	s, err := h.stats.Get(context.Background())
	if err != nil {
		h.sendMessage(chatID, "❌ Ошибка получения статистики: "+err.Error())
		return
	}

	uptime := time.Since(h.startTime)
	days := int(uptime.Hours()) / 24
	hours := int(uptime.Hours()) % 24
	mins := int(uptime.Minutes()) % 60
	uptimeStr := fmt.Sprintf("%dд %dч %dм", days, hours, mins)

	text := fmt.Sprintf(
		"📊 <b>Streetwear Finder — Статистика</b>\n\n"+
			"👥 <b>Пользователи</b>\n"+
			"  Всего: <b>%d</b>\n"+
			"  Новых сегодня: <b>%d</b>\n"+
			"  Новых за 7 дней: <b>%d</b>\n\n"+
			"🔍 <b>Запросы</b>\n"+
			"  Всего: <b>%d</b>\n"+
			"  Сегодня: <b>%d</b>\n"+
			"  Вчера: <b>%d</b>\n\n"+
			"⚙️ <b>Система</b>\n"+
			"  Uptime: <b>%s</b>",
		s.UsersTotal, s.UsersToday, s.UsersWeek,
		s.QueriesTotal, s.QueriesToday, s.QueriesYest,
		uptimeStr,
	)

	h.sendMessage(chatID, text)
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

func (h *BotHandler) sendMessage(chatID int64, text string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", h.botToken)
	payload := map[string]any{
		"chat_id":    chatID,
		"parse_mode": "HTML",
		"text":       text,
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("sendMessage error: %v", err)
		return
	}
	defer resp.Body.Close()
}
