package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/streetfinder/app/internal/model"
)

type QueryRepository struct {
	db *pgxpool.Pool
}

func NewQueryRepository(db *pgxpool.Pool) *QueryRepository {
	return &QueryRepository{db: db}
}

func (r *QueryRepository) Create(ctx context.Context, userID int64, imageURL string) (*model.Query, error) {
	q := &model.Query{}
	err := r.db.QueryRow(ctx, `
		INSERT INTO queries (user_id, image_url, result, similar_items, status)
		VALUES ($1, $2, '{}', '[]', 'pending')
		RETURNING id, user_id, image_url, result, similar_items, status, processing_ms, created_at
	`, userID, imageURL).Scan(
		&q.ID, &q.UserID, &q.ImageURL, &q.Result, &q.SimilarItems,
		&q.Status, &q.ProcessingMS, &q.CreatedAt,
	)
	return q, err
}

func (r *QueryRepository) UpdateResult(ctx context.Context, id int64, result *model.VisionResult, processingMS int) error {
	similar := result.SimilarItems
	if similar == nil {
		similar = []model.SimilarItem{}
	}
	similarJSON, err := json.Marshal(similar)
	if err != nil {
		return err
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, `
		UPDATE queries
		SET result = $1, similar_items = $2, status = 'done', processing_ms = $3
		WHERE id = $4
	`, resultJSON, similarJSON, processingMS, id)
	return err
}

func (r *QueryRepository) SetProcessing(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE queries SET status = 'processing' WHERE id = $1
	`, id)
	return err
}

func (r *QueryRepository) SetFailed(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE queries SET status = 'failed' WHERE id = $1
	`, id)
	return err
}

func (r *QueryRepository) UpdateImageURL(ctx context.Context, id int64, imageURL string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE queries SET image_url = $1 WHERE id = $2
	`, imageURL, id)
	return err
}

func (r *QueryRepository) GetByID(ctx context.Context, id, userID int64) (*model.Query, error) {
	q := &model.Query{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, image_url, result, similar_items, status, processing_ms, created_at
		FROM queries WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&q.ID, &q.UserID, &q.ImageURL, &q.Result, &q.SimilarItems,
		&q.Status, &q.ProcessingMS, &q.CreatedAt,
	)
	return q, err
}

func (r *QueryRepository) ListByUser(ctx context.Context, userID int64, limit, offset int) ([]*model.Query, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, image_url, result, similar_items, status, processing_ms, created_at
		FROM queries WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	queries := make([]*model.Query, 0)
	for rows.Next() {
		q := &model.Query{}
		if err := rows.Scan(
			&q.ID, &q.UserID, &q.ImageURL, &q.Result, &q.SimilarItems,
			&q.Status, &q.ProcessingMS, &q.CreatedAt,
		); err != nil {
			return nil, err
		}
		queries = append(queries, q)
	}
	return queries, rows.Err()
}

func (r *QueryRepository) Delete(ctx context.Context, id, userID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM queries WHERE id = $1 AND user_id = $2
	`, id, userID)
	return err
}
