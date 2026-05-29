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
// Хаб переживает рестарт только в памяти — без Redis/etcd. Это OK потому что
// если сервер упал, query всё равно потеряется на этапе runVision. Юзер
// получит phase=failed через таймаут SSE.
type EventHub struct {
	mu   sync.Mutex
	subs map[int64][]chan StreamEvent
}

func NewEventHub() *EventHub {
	return &EventHub{subs: make(map[int64][]chan StreamEvent)}
}

// Subscribe возвращает канал, в который Publish будет слать события для
// указанного queryID. Вызывающий ОБЯЗАН вызвать Unsubscribe при завершении,
// иначе утечка горутины + памяти в subs.
func (h *EventHub) Subscribe(queryID int64) chan StreamEvent {
	ch := make(chan StreamEvent, 8)
	h.mu.Lock()
	h.subs[queryID] = append(h.subs[queryID], ch)
	h.mu.Unlock()
	return ch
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
func (h *EventHub) Publish(queryID int64, ev StreamEvent) {
	h.mu.Lock()
	snapshot := append([]chan StreamEvent(nil), h.subs[queryID]...)
	h.mu.Unlock()
	for _, ch := range snapshot {
		select {
		case ch <- ev:
		default:
		}
	}
}
