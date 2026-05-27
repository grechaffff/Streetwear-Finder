package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Stats struct {
	// ─── Базовое: пользователи и запросы ───
	UsersTotal   int
	UsersToday   int
	UsersWeek    int
	QueriesTotal int
	QueriesToday int
	QueriesYest  int
	Sources      []SourceStat

	// ─── Качество распознавания (feedback за 7 дней) ───
	FeedbackCorrect int
	FeedbackWrong   int
	FeedbackUnknown int

	// ─── Продуктовые события за 7 дней ───
	TopShops       []ShopStat  // куда чаще всего уходят
	TopWrongBrands []BrandStat // что юзеры дописывают как реальный бренд
	ShareClicks7d  int
}

type SourceStat struct {
	Source string
	Count  int
}

type ShopStat struct {
	Shop   string
	Clicks int
}

type BrandStat struct {
	Brand string
	Count int
}

type StatsRepository struct {
	db *pgxpool.Pool
}

func NewStatsRepository(db *pgxpool.Pool) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) Get(ctx context.Context) (*Stats, error) {
	s := &Stats{}

	// Базовый блок
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM users)                                                     AS users_total,
			(SELECT COUNT(*) FROM users WHERE created_at >= CURRENT_DATE)                   AS users_today,
			(SELECT COUNT(*) FROM users WHERE created_at >= CURRENT_DATE - INTERVAL '7 days') AS users_week,
			(SELECT COUNT(*) FROM queries WHERE status = 'done')                            AS queries_total,
			(SELECT COUNT(*) FROM queries WHERE status = 'done' AND created_at >= CURRENT_DATE) AS queries_today,
			(SELECT COUNT(*) FROM queries WHERE status = 'done'
				AND created_at >= CURRENT_DATE - INTERVAL '1 day'
				AND created_at < CURRENT_DATE)                                              AS queries_yest
	`).Scan(
		&s.UsersTotal, &s.UsersToday, &s.UsersWeek,
		&s.QueriesTotal, &s.QueriesToday, &s.QueriesYest,
	)
	if err != nil {
		return s, err
	}

	// Источники регистрации
	rows, err := r.db.Query(ctx, `
		SELECT source, COUNT(*) AS cnt
		FROM users
		WHERE source != ''
		GROUP BY source
		ORDER BY cnt DESC
	`)
	if err == nil {
		for rows.Next() {
			var ss SourceStat
			if err := rows.Scan(&ss.Source, &ss.Count); err == nil {
				s.Sources = append(s.Sources, ss)
			}
		}
		rows.Close()
	}

	// Качество распознавания: feedback verdict за 7 дней
	fbRows, err := r.db.Query(ctx, `
		SELECT verdict, COUNT(*) AS cnt
		FROM feedback
		WHERE created_at >= CURRENT_DATE - INTERVAL '7 days'
		GROUP BY verdict
	`)
	if err == nil {
		for fbRows.Next() {
			var verdict string
			var cnt int
			if err := fbRows.Scan(&verdict, &cnt); err == nil {
				switch verdict {
				case "correct":
					s.FeedbackCorrect = cnt
				case "wrong":
					s.FeedbackWrong = cnt
				case "unknown":
					s.FeedbackUnknown = cnt
				}
			}
		}
		fbRows.Close()
	}

	// Топ магазинов по shop_click за 7 дней
	shopRows, err := r.db.Query(ctx, `
		SELECT target, COUNT(*) AS cnt
		FROM metric_events
		WHERE event = 'shop_click'
		  AND target IS NOT NULL
		  AND created_at >= CURRENT_DATE - INTERVAL '7 days'
		GROUP BY target
		ORDER BY cnt DESC
		LIMIT 8
	`)
	if err == nil {
		for shopRows.Next() {
			var ss ShopStat
			if err := shopRows.Scan(&ss.Shop, &ss.Clicks); err == nil {
				s.TopShops = append(s.TopShops, ss)
			}
		}
		shopRows.Close()
	}

	// Топ wrong-брендов: что юзеры сами вписали как правильный ответ
	brandRows, err := r.db.Query(ctx, `
		SELECT real_brand, COUNT(*) AS cnt
		FROM feedback
		WHERE verdict = 'wrong'
		  AND real_brand IS NOT NULL AND real_brand != ''
		  AND created_at >= CURRENT_DATE - INTERVAL '7 days'
		GROUP BY real_brand
		ORDER BY cnt DESC
		LIMIT 6
	`)
	if err == nil {
		for brandRows.Next() {
			var bs BrandStat
			if err := brandRows.Scan(&bs.Brand, &bs.Count); err == nil {
				s.TopWrongBrands = append(s.TopWrongBrands, bs)
			}
		}
		brandRows.Close()
	}

	// Share clicks за 7 дней
	_ = r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM metric_events
		WHERE event = 'share_click'
		  AND created_at >= CURRENT_DATE - INTERVAL '7 days'
	`).Scan(&s.ShareClicks7d)

	return s, nil
}
