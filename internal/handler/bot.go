package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/streetfinder/app/internal/repository"
)

type BotHandler struct {
	botToken      string
	appURL        string
	ownerID       int64
	webhookSecret string
	stats         *repository.StatsRepository
	users         *repository.UserRepository
	startTime     time.Time

	// pendingMsg — черновик рассылки, ожидающий подтверждения через
	// /broadcast_send. Двухшаговая отправка защищает от случайного блата по
	// всей базе. mu защищает доступ из webhook-горутин.
	mu         sync.Mutex
	pendingMsg string
}

func NewBotHandler(botToken, appURL, webhookSecret string, ownerID int64, stats *repository.StatsRepository, users *repository.UserRepository) *BotHandler {
	return &BotHandler{
		botToken:      botToken,
		appURL:        appURL,
		ownerID:       ownerID,
		webhookSecret: webhookSecret,
		stats:         stats,
		users:         users,
		startTime:     time.Now(),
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

// SetWebhook регистрирует webhook в Telegram при старте сервера. Если задан
// webhookSecret — Telegram будет слать его в заголовке X-Telegram-Bot-Api-
// Secret-Token, и мы проверяем его в Webhook (защита от поддельных апдейтов,
// в т.ч. фейковых successful_payment).
func (h *BotHandler) SetWebhook(webhookURL string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/setWebhook", h.botToken)
	payload := map[string]string{"url": webhookURL}
	if h.webhookSecret != "" {
		payload["secret_token"] = h.webhookSecret
	}
	body, _ := json.Marshal(payload)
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

// NotifyLike уведомляет автора находки, что её лайкнули в ленте. Главная петля
// возврата: тёплый персональный повод снова открыть приложение. Сообщение идёт
// с кнопкой открытия ленты (переиспользуем sendBroadcast).
func (h *BotHandler) NotifyLike(telegramID int64, brand string) {
	if telegramID == 0 {
		return
	}
	subject := "твою находку"
	if b := strings.TrimSpace(brand); b != "" && !strings.EqualFold(b, "unknown") {
		subject = "твою находку <b>" + html.EscapeString(b) + "</b>"
	}
	text := "❤️ Кто-то лайкнул " + subject + " в ленте!\nЗагляни, что ещё находят 👀"
	h.sendBroadcast(telegramID, text)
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
		// SuccessfulPayment приходит после оплаты звёздами.
		SuccessfulPayment *struct {
			Currency                string `json:"currency"`
			TotalAmount             int    `json:"total_amount"`
			InvoicePayload          string `json:"invoice_payload"`
			TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
		} `json:"successful_payment"`
	} `json:"message"`
	// PreCheckoutQuery — Telegram спрашивает подтверждение перед списанием
	// звёзд; нужно ответить ok в течение 10 секунд, иначе платёж отменится.
	PreCheckoutQuery *struct {
		ID             string `json:"id"`
		InvoicePayload string `json:"invoice_payload"`
	} `json:"pre_checkout_query"`
}

func (h *BotHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	// Проверка секрета: отсекаем поддельные апдейты (например фейковый
	// successful_payment ради бесплатных кредитов). Если секрет не задан —
	// пропускаем (но крединг тогда отключён, см. handleSuccessfulPayment).
	if h.webhookSecret != "" && r.Header.Get("X-Telegram-Bot-Api-Secret-Token") != h.webhookSecret {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// Ограничиваем размер тела — публичный роут, защита от раздувания памяти.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var upd tgUpdate
	if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Платёжный поток звёзд: сначала pre_checkout (подтверждаем), затем
	// successful_payment в обычном сообщении (начисляем кредиты).
	if upd.PreCheckoutQuery != nil {
		h.answerPreCheckout(upd.PreCheckoutQuery.ID)
		w.WriteHeader(http.StatusOK)
		return
	}

	if upd.Message == nil {
		w.WriteHeader(http.StatusOK)
		return
	}

	if upd.Message.SuccessfulPayment != nil {
		if err := h.handleSuccessfulPayment(
			upd.Message.Chat.ID,
			upd.Message.SuccessfulPayment.InvoicePayload,
			upd.Message.SuccessfulPayment.TelegramPaymentChargeID,
		); err != nil {
			// Транзиентная ошибка начисления — отдаём не-2xx, чтобы Telegram
			// повторил апдейт (CreditPurchase идемпотентен по charge_id).
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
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
	case text == "/broadcast_send":
		if h.isOwner(upd.Message.From.ID) {
			h.runBroadcast(upd.Message.Chat.ID)
		} else {
			h.sendMessage(upd.Message.Chat.ID, "⛔ Команда доступна только администратору.")
		}
	case text == "/broadcast_cancel":
		if h.isOwner(upd.Message.From.ID) {
			h.mu.Lock()
			h.pendingMsg = ""
			h.mu.Unlock()
			h.sendMessage(upd.Message.Chat.ID, "🗑 Черновик рассылки удалён.")
		} else {
			h.sendMessage(upd.Message.Chat.ID, "⛔ Команда доступна только администратору.")
		}
	case strings.HasPrefix(text, "/broadcast"):
		if h.isOwner(upd.Message.From.ID) {
			h.stageBroadcast(upd.Message.Chat.ID, strings.TrimSpace(strings.TrimPrefix(text, "/broadcast")))
		} else {
			h.sendMessage(upd.Message.Chat.ID, "⛔ Команда доступна только администратору.")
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
			"<i>5 бесплатных распознаваний в день.</i>",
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

// isOwner — рассылка разрешена только владельцу. Если OWNER_ID не задан
// (h.ownerID == 0), рассылка недоступна никому — чтобы случайно не дать доступ
// к блату по всей базе в неправильно сконфигурированном окружении.
func (h *BotHandler) isOwner(fromID int64) bool {
	return h.ownerID != 0 && fromID == h.ownerID
}

// stageBroadcast сохраняет черновик рассылки и показывает админу превью ровно
// так, как его увидят пользователи (с кнопкой «Открыть»), плюс число
// получателей. Реальная отправка — отдельной командой /broadcast_send.
func (h *BotHandler) stageBroadcast(chatID int64, body string) {
	if body == "" {
		h.sendMessage(chatID, "📣 <b>Рассылка</b>\n\nИспользование:\n<code>/broadcast текст сообщения</code>\n\nПоддерживается HTML (&lt;b&gt;, &lt;i&gt;). После черновика подтверди отправку — <code>/broadcast_send</code>.")
		return
	}

	h.mu.Lock()
	h.pendingMsg = body
	h.mu.Unlock()

	ids, err := h.users.ListAllTelegramIDs(context.Background())
	if err != nil {
		h.sendMessage(chatID, "❌ Ошибка подсчёта получателей: "+err.Error())
		return
	}

	// Превью — тем же методом, что и реальная рассылка (с кнопкой).
	h.sendBroadcast(chatID, body)
	h.sendMessage(chatID, fmt.Sprintf(
		"👆 Так увидят пользователи.\nПолучателей: <b>%d</b>\n\nОтправить — /broadcast_send\nОтменить — /broadcast_cancel",
		len(ids),
	))
}

// runBroadcast рассылает сохранённый черновик всем пользователям. Отправка идёт
// в фоне с паузой ~50мс между сообщениями (≈20/сек — под лимиты Telegram),
// 429 (flood) обрабатывается с учётом retry_after. По завершении админу
// приходит сводка доставлено/не доставлено.
func (h *BotHandler) runBroadcast(adminChat int64) {
	h.mu.Lock()
	text := h.pendingMsg
	h.pendingMsg = ""
	h.mu.Unlock()

	if text == "" {
		h.sendMessage(adminChat, "Нет черновика. Сначала: <code>/broadcast текст</code>")
		return
	}

	ids, err := h.users.ListAllTelegramIDs(context.Background())
	if err != nil {
		h.sendMessage(adminChat, "❌ Ошибка получения списка юзеров: "+err.Error())
		return
	}

	h.sendMessage(adminChat, fmt.Sprintf("📣 Рассылка пошла: <b>%d</b> получателей. Сообщу по завершении.", len(ids)))

	go func() {
		sent, failed := 0, 0
		for _, id := range ids {
			if h.sendBroadcast(id, text) {
				sent++
			} else {
				failed++
			}
			time.Sleep(50 * time.Millisecond)
		}
		h.sendMessage(adminChat, fmt.Sprintf(
			"✅ Рассылка завершена.\nДоставлено: <b>%d</b>\nНе доставлено (блок/ошибка): <b>%d</b>",
			sent, failed,
		))
	}()
}

// sendBroadcast отправляет одно сообщение рассылки с кнопкой открытия Mini App.
// Возвращает true при успехе. На 429 (flood control) ждёт retry_after и делает
// один повтор. 403 (юзер заблокировал бота) — обычный неуспех, не критично.
func (h *BotHandler) sendBroadcast(chatID int64, text string) bool {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", h.botToken)
	payload := map[string]any{
		"chat_id":    chatID,
		"parse_mode": "HTML",
		"text":       text,
		"reply_markup": map[string]any{
			"inline_keyboard": [][]map[string]any{
				{
					{
						"text":    "🔥 Открыть ленту находок",
						"web_app": map[string]string{"url": h.appURL},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		var r struct {
			Parameters struct {
				RetryAfter int `json:"retry_after"`
			} `json:"parameters"`
		}
		json.NewDecoder(resp.Body).Decode(&r)
		wait := r.Parameters.RetryAfter
		if wait <= 0 {
			wait = 1
		}
		time.Sleep(time.Duration(wait) * time.Second)
		return h.sendBroadcast(chatID, text)
	}

	return resp.StatusCode == http.StatusOK
}

// answerPreCheckout подтверждает Telegram, что заказ валиден и можно списывать
// звёзды. Для цифровых паков всегда ok — товар выдаём сразу после оплаты.
func (h *BotHandler) answerPreCheckout(queryID string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/answerPreCheckoutQuery", h.botToken)
	body, _ := json.Marshal(map[string]any{
		"pre_checkout_query_id": queryID,
		"ok":                    true,
	})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("answerPreCheckout: %v", err)
		return
	}
	resp.Body.Close()
}

// handleSuccessfulPayment начисляет кредиты после оплаты звёздами. payload —
// "<userID>:<packID>". Идемпотентность по charge_id (см. CreditPurchase):
// повторный апдатей не начислит дважды.
// handleSuccessfulPayment начисляет кредиты. Возвращает ошибку только для
// транзиентных сбоев (БД) — тогда webhook отдаёт 500 и Telegram повторит апдейт.
// Невалидный payload — возврат nil (повтор не поможет, просто ack).
func (h *BotHandler) handleSuccessfulPayment(chatID int64, payload, chargeID string) error {
	// Без секрета webhook подделываем — не доверяем платёжным апдейтам и не
	// начисляем (продажа инвойсов тоже отключена, см. BillingHandler).
	if h.webhookSecret == "" {
		log.Printf("payment ignored: TELEGRAM_WEBHOOK_SECRET not configured")
		return nil
	}
	parts := strings.SplitN(payload, ":", 2)
	if len(parts) != 2 {
		log.Printf("payment: bad payload %q", payload)
		return nil
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		log.Printf("payment: bad user id in payload %q", payload)
		return nil
	}
	pack, ok := packByID(parts[1])
	if !ok {
		log.Printf("payment: unknown pack in payload %q", payload)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	credited, err := h.users.CreditPurchase(ctx, userID, pack.ID, pack.Credits, pack.Stars, chargeID)
	if err != nil {
		log.Printf("payment: credit user %d: %v", userID, err)
		return err // транзиентно → 500 → Telegram повторит (идемпотентно)
	}
	if credited {
		h.sendMessage(chatID, fmt.Sprintf(
			"✅ Оплата прошла! Начислено <b>%d</b> распознаваний.\nЗагружай фото — узнаем любой бренд 🔍",
			pack.Credits,
		))
	}
	return nil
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
