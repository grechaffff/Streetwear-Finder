package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Stats struct {
	UsersTotal   int
	UsersToday   int
	UsersWeek    int
	QueriesTotal int
	QueriesToday int
	QueriesYest  int
	Sources      []SourceStat
}

type SourceStat struct {
	Source string
	Count  int
}

type StatsRepository struct {
	db *pgxpool.Pool
}

func NewStatsRepository(db *pgxpool.Pool) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) Get(ctx context.Context) (*Stats, error) {
	s := &Stats{}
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

	rows, err := r.db.Query(ctx, `
		SELECT source, COUNT(*) AS cnt
		FROM users
		WHERE source != ''
		GROUP BY source
		ORDER BY cnt DESC
	`)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var ss SourceStat
		if err := rows.Scan(&ss.Source, &ss.Count); err == nil {
			s.Sources = append(s.Sources, ss)
		}
	}
	return s, nil
}
