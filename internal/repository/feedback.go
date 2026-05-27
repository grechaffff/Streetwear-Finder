package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/streetfinder/app/internal/model"
)

type FeedbackRepository struct {
	db *pgxpool.Pool
}

func NewFeedbackRepository(db *pgxpool.Pool) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

// Upsert сохраняет или обновляет фидбек по паре (query_id, user_id) — юзер может
// передумать и переотметить результат. real_brand="" сохраняется как NULL.
func (r *FeedbackRepository) Upsert(ctx context.Context, queryID, userID int64, verdict model.Verdict, realBrand string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO feedback (query_id, user_id, verdict, real_brand)
		VALUES ($1, $2, $3, NULLIF($4, ''))
		ON CONFLICT (query_id, user_id) DO UPDATE
		SET verdict    = EXCLUDED.verdict,
		    real_brand = EXCLUDED.real_brand,
		    created_at = NOW()
	`, queryID, userID, verdict, realBrand)
	return err
}

// GetByQuery возвращает текущий фидбек юзера на этот запрос (если есть).
func (r *FeedbackRepository) GetByQuery(ctx context.Context, queryID, userID int64) (*model.Feedback, error) {
	f := &model.Feedback{}
	var realBrand *string
	err := r.db.QueryRow(ctx, `
		SELECT id, query_id, user_id, verdict, real_brand, created_at
		FROM feedback WHERE query_id = $1 AND user_id = $2
	`, queryID, userID).Scan(&f.ID, &f.QueryID, &f.UserID, &f.Verdict, &realBrand, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	if realBrand != nil {
		f.RealBrand = *realBrand
	}
	return f, nil
}
