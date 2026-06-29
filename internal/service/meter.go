package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/streetfinder/app/internal/repository"
)

// ReserveKind — чем оплачен слот распознавания: бесплатным дневным лимитом,
// купленным кредитом, или без лимита (dev). Нужен, чтобы корректно вернуть слот
// при неудачном распознавании.
type ReserveKind string

const (
	KindFree      ReserveKind = "free"
	KindPaid      ReserveKind = "paid"
	KindUnlimited ReserveKind = "unlimited"
)

// MeterService считает квоту распознаваний: сначала бесплатные дневные (в Redis,
// сбрасываются сами), затем купленные кредиты (в Postgres). Резерв происходит до
// запуска Vision; если распознавание не удалось — слот возвращается (Refund).
type MeterService struct {
	rdb       *redis.Client
	users     *repository.UserRepository
	freeLimit int // 0 = безлимит (dev/тесты)
}

func NewMeterService(rdb *redis.Client, users *repository.UserRepository, freeLimit int) *MeterService {
	return &MeterService{rdb: rdb, users: users, freeLimit: freeLimit}
}

// maxRefundsPerDay ограничивает число возвратов слота за промах в сутки. Без
// этого можно было бы бесконечно гонять дорогой Vision «мусорными» фото (каждый
// промах возвращает слот). Честному юзеру 10 промахов в день с запасом хватает.
const maxRefundsPerDay = 10

func dayKey(userID int64) string {
	return fmt.Sprintf("ratelimit:%d:%s", userID, time.Now().Format("2006-01-02"))
}

func refundKey(userID int64) string {
	return fmt.Sprintf("refunds:%d:%s", userID, time.Now().Format("2006-01-02"))
}

// Reserve пытается зарезервировать слот: сначала бесплатный дневной, затем
// кредит. ok=false означает, что лимит исчерпан и кредитов нет — фронт показывает
// экран покупки.
func (m *MeterService) Reserve(ctx context.Context, userID int64) (ReserveKind, bool, error) {
	if m.freeLimit <= 0 {
		return KindUnlimited, true, nil
	}

	key := dayKey(userID)
	count, err := m.rdb.Incr(ctx, key).Result()
	if err != nil {
		// Redis недоступен — не блокируем юзеров, пропускаем как безлимит.
		return KindUnlimited, true, nil
	}
	if count == 1 {
		m.rdb.Expire(ctx, key, 25*time.Hour)
	}
	if count <= int64(m.freeLimit) {
		return KindFree, true, nil
	}

	// Бесплатные на сегодня кончились — откатываем лишний инкремент и пробуем
	// списать кредит.
	m.rdb.Decr(ctx, key)
	ok, err := m.users.SpendCredit(ctx, userID)
	if err != nil {
		return "", false, err
	}
	if ok {
		return KindPaid, true, nil
	}
	return "", false, nil
}

// Refund — возврат за «промах» распознавания (низкая уверенность / unknown).
// Возвращаем ТОЛЬКО платный кредит: бесплатный дневной слот тратится за любую
// попытку, успешную или нет (5 бесплатных попыток в день — таков дизайн).
// «Не списывать за промах» действует только на купленные звёздами кредиты.
// Не более maxRefundsPerDay возвратов в сутки — анти-абуз спама промахами на
// одном кредите; сверх лимита кредит списывается как обычно.
func (m *MeterService) Refund(ctx context.Context, userID int64, kind ReserveKind) {
	if kind != KindPaid {
		return
	}

	rkey := refundKey(userID)
	rc, err := m.rdb.Incr(ctx, rkey).Result()
	if err == nil {
		if rc == 1 {
			m.rdb.Expire(ctx, rkey, 25*time.Hour)
		}
		if rc > int64(maxRefundsPerDay) {
			return // лимит возвратов исчерпан — кредит не возвращаем
		}
	}

	_ = m.users.AddCredits(ctx, userID, 1)
}

// RefundSystem — возврат при СИСТЕМНОМ сбое (Vision/БД упали, не вина юзера).
// Здесь возвращаем что зарезервировали, включая бесплатный слот: за наш сбой
// списывать попытку нечестно. Без учёта лимита возвратов.
func (m *MeterService) RefundSystem(ctx context.Context, userID int64, kind ReserveKind) {
	switch kind {
	case KindFree:
		m.rdb.Decr(ctx, dayKey(userID))
	case KindPaid:
		_ = m.users.AddCredits(ctx, userID, 1)
	}
}

// Balance — сколько бесплатных распознаваний осталось сегодня и сколько кредитов
// на балансе. freeLimit=0 (безлимит) отдаём как есть, фронт это поймёт.
func (m *MeterService) Balance(ctx context.Context, userID int64) (freeRemaining, freeLimit, credits int, err error) {
	credits, err = m.users.GetCredits(ctx, userID)
	if err != nil {
		return 0, m.freeLimit, 0, err
	}
	if m.freeLimit <= 0 {
		return 0, 0, credits, nil
	}
	used, _ := m.rdb.Get(ctx, dayKey(userID)).Int()
	if used < 0 {
		used = 0 // защита от ухода счётчика в минус (возврат на стыке суток)
	}
	freeRemaining = m.freeLimit - used
	if freeRemaining < 0 {
		freeRemaining = 0
	}
	return freeRemaining, m.freeLimit, credits, nil
}

// FreeLimit — настроенный дневной бесплатный лимит.
func (m *MeterService) FreeLimit() int { return m.freeLimit }
