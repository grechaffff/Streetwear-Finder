package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/streetfinder/app/internal/repository"
)

type BotHandler struct {
	botToken  string
	appURL    string
	ownerID   int64
	stats     *repository.StatsRepository
	users     *repository.UserRepository
	startTime time.Time
}

func NewBotHandler(botToken, appURL string, ownerID int64, stats *repository.StatsRepository, users *repository.UserRepository) *BotHandler {
	return &BotHandler{
		botToken:  botToken,
		appURL:    appURL,
		ownerID:   ownerID,
		stats:     stats,
		users:     users,
		startTime: time.Now(),
	}
}

// SetCommands регистрирует команды бота — они появляются при вводе / в Telegram.
func (h *BotHandler) SetCommands() error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/setMyCommands", h.botToken)
	body, _ := json.Marshal(map[string]any{
		"commands": []map[string]string{
			{"command": "start", "description": "Открыть Streetwear Finder"},
			{"command": "stats", "description": "Статистика (только для админа)"},
		},
	})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var result struct {
		OK bool `json:"ok"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	if !result.OK {
		return fmt.Errorf("setMyCommands failed")
	}
	log.Println("telegram bot commands registered")
	return nil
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

	text := upd.Message.Text
	switch {
	case text == "/start" || strings.HasPrefix(text, "/start "):
		source := "organic"
		if parts := strings.SplitN(text, " ", 2); len(parts) == 2 && parts[1] != "" {
			source = parts[1]
		}
		h.users.Upsert(context.Background(), upd.Message.From.ID, "", "", source)
		h.sendWelcome(upd.Message.Chat.ID)
	case text == "/stats":
		if h.ownerID != 0 && upd.Message.From.ID != h.ownerID {
			h.sendMessage(upd.Message.Chat.ID, "⛔ Команда доступна только администратору.")
		} else {
			h.sendStats(upd.Message.Chat.ID)
		}
	default:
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

	// ─── Качество распознавания за 7 дней ───
	totalFb := s.FeedbackCorrect + s.FeedbackWrong + s.FeedbackUnknown
	qualityBlock := "🎯 <b>Качество (7д)</b>\n  Пока без оценок\n"
	if totalFb > 0 {
		pct := func(n int) int { return n * 100 / totalFb }
		qualityBlock = fmt.Sprintf(
			"🎯 <b>Качество (7д)</b>\n"+
				"  ✓ Верно: <b>%d</b> (%d%%)\n"+
				"  ✗ Не то: <b>%d</b> (%d%%)\n"+
				"  ? Не уверен: <b>%d</b> (%d%%)\n",
			s.FeedbackCorrect, pct(s.FeedbackCorrect),
			s.FeedbackWrong, pct(s.FeedbackWrong),
			s.FeedbackUnknown, pct(s.FeedbackUnknown),
		)
	}

	// ─── Куда уходят: топ магазинов ───
	shopsBlock := ""
	if len(s.TopShops) > 0 {
		shopsBlock = "\n🛒 <b>Топ магазинов (7д)</b>\n"
		for _, sh := range s.TopShops {
			shopsBlock += fmt.Sprintf("  %s: <b>%d</b>\n", sh.Shop, sh.Clicks)
		}
	}

	// ─── Что юзеры дописывают как реальный бренд ───
	wrongBrandsBlock := ""
	if len(s.TopWrongBrands) > 0 {
		wrongBrandsBlock = "\n🏷 <b>Где мы промахиваемся (7д)</b>\n"
		for _, bs := range s.TopWrongBrands {
			wrongBrandsBlock += fmt.Sprintf("  %s × <b>%d</b>\n", bs.Brand, bs.Count)
		}
	}

	// ─── Виральность ───
	viralBlock := ""
	if s.ShareClicks7d > 0 {
		viralBlock = fmt.Sprintf("\n📤 <b>Шерили в TG (7д):</b> <b>%d</b> раз\n", s.ShareClicks7d)
	}

	sourcesText := ""
	if len(s.Sources) > 0 {
		sourcesText = "\n📱 <b>Источники</b>\n"
		for _, ss := range s.Sources {
			sourcesText += fmt.Sprintf("  %s: <b>%d</b>\n", ss.Source, ss.Count)
		}
	}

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
			"%s"+ // качество
			"%s"+ // магазины
			"%s"+ // wrong brands
			"%s"+ // виральность
			"%s"+ // источники
			"\n⚙️ <b>Система</b>\n  Uptime: <b>%s</b>",
		s.UsersTotal, s.UsersToday, s.UsersWeek,
		s.QueriesTotal, s.QueriesToday, s.QueriesYest,
		qualityBlock, shopsBlock, wrongBrandsBlock, viralBlock, sourcesText,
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
