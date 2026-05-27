package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MetricsRepository struct {
	db *pgxpool.Pool
}

func NewMetricsRepository(db *pgxpool.Pool) *MetricsRepository {
	return &MetricsRepository{db: db}
}

// LogEvent — fire-and-forget запись события. Не возвращает данные, ошибки не
// должны прерывать пользовательский поток (записывает вызывающий код в лог,
// но не показывает юзеру).
func (r *MetricsRepository) LogEvent(ctx context.Context, userID *int64, event, target string, queryID *int64, meta map[string]any) error {
	metaJSON, err := json.Marshal(meta)
	if err != nil || len(metaJSON) == 0 || string(metaJSON) == "null" {
		metaJSON = []byte("{}")
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO metric_events (user_id, event, target, query_id, meta)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5)
	`, userID, event, target, queryID, metaJSON)
	return err
}
