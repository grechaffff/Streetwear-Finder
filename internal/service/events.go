package service

import "sync"

// StreamEvent — одна фазовая отметка в pipeline обработки фото. Публикуется
// из runVision и доставляется до SSE-подписчика. Цель — показать юзеру бренд
// сразу после первого прохода (через 5-8с), пока Vision продолжает retry/style.
type StreamEvent struct {
	Phase           string `json:"phase"` // analyzing|first_brand|refining|done|failed
	Brand           string `json:"brand,omitempty"`
	BrandHypothesis string `json:"brand_hypothesis,omitempty"`
	ConfidenceScore int    `json:"confidence_score,omitempty"`
}

// EventHub — in-memory pub/sub по queryID. Один queryID может иметь несколько
// подписчиков (юзер открыл вкладку дважды). Каналы буферизованы — если
// подписчик медленный, события дропаются (а не блокируют publisher).
//
// last хранит ПОСЛЕДНЕЕ ненефинальное событие на queryID — нужно для случая
// когда клиент открывает SSE уже после того как runVision опубликовал
// first_brand. Subscribe вернёт это событие, чтобы клиент не видел пустой
// analyzing вместо актуального бренда.
//
// Хаб переживает рестарт только в памяти — без Redis/etcd. Если сервер
// упал, query всё равно потеряется в runVision; юзер получит phase=failed
// через таймаут SSE.
type EventHub struct {
	mu   sync.Mutex
	subs map[int64][]chan StreamEvent
	last map[int64]StreamEvent
}

func NewEventHub() *EventHub {
	return &EventHub{
		subs: make(map[int64][]chan StreamEvent),
		last: make(map[int64]StreamEvent),
	}
}

// Subscribe возвращает канал плюс последнее закешированное событие (если
// есть). Вызывающий ОБЯЗАН вызвать Unsubscribe при завершении.
// Второй return — *StreamEvent для compact zero-value semantics: nil если
// для queryID ещё не было ни одного Publish.
func (h *EventHub) Subscribe(queryID int64) (chan StreamEvent, *StreamEvent) {
	ch := make(chan StreamEvent, 8)
	h.mu.Lock()
	h.subs[queryID] = append(h.subs[queryID], ch)
	var lastEv *StreamEvent
	if ev, ok := h.last[queryID]; ok {
		lastEv = &ev
	}
	h.mu.Unlock()
	return ch, lastEv
}

// Unsubscribe удаляет канал из списка. Канал НЕ закрывается — это сделал бы
// race с Publish (отправка в закрытый канал = panic). Подписчик понимает что
// пора уходить либо по событию phase=done/failed, либо по своему ctx.Done().
func (h *EventHub) Unsubscribe(queryID int64, ch chan StreamEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	subs := h.subs[queryID]
	for i, s := range subs {
		if s == ch {
			h.subs[queryID] = append(subs[:i], subs[i+1:]...)
			break
		}
	}
	if len(h.subs[queryID]) == 0 {
		delete(h.subs, queryID)
	}
}

// Publish рассылает событие всем текущим подписчикам queryID. Не блокирует:
// если буфер подписчика полон — событие для него дропается. В нашем случае
// (≤6 событий на запрос, буфер 8) это безопасно.
//
// Финальные события (done/failed) очищают last-кеш — query завершён, нет
// смысла держать его в памяти.
func (h *EventHub) Publish(queryID int64, ev StreamEvent) {
	h.mu.Lock()
	if ev.Phase == "done" || ev.Phase == "failed" {
		delete(h.last, queryID)
	} else {
		h.last[queryID] = ev
	}
	snapshot := append([]chan StreamEvent(nil), h.subs[queryID]...)
	h.mu.Unlock()
	for _, ch := range snapshot {
		select {
		case ch <- ev:
		default:
		}
	}
}
