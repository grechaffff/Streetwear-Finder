package repository

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/streetfinder/app/internal/model"
)

// feedThreshold — минимальный confidence_score, при котором удачное
// распознавание попадает в публичную ленту находок. Ниже — не показываем,
// чтобы не засорять ленту сомнительными результатами.
const feedThreshold = 70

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

	// Право на попадание в ленту: уверенно опознанный бренд. Публичность
	// картинки (image_url) добавляется условием в SQL — на этот момент она
	// уже финальная (S3-загрузка идёт до runVision). См. migrations/007_feed.sql.
	brand := strings.TrimSpace(strings.ToLower(result.Brand))
	feedEligible := result.ConfidenceScore >= feedThreshold &&
		brand != "" && brand != "unknown" && brand != "неизвестный бренд"

	_, err = r.db.Exec(ctx, `
		UPDATE queries
		SET result = $1, similar_items = $2, status = 'done', processing_ms = $3,
		    is_public = ($4 AND image_url LIKE 'http%' AND image_url NOT LIKE '%minio%')
		WHERE id = $5
	`, resultJSON, similarJSON, processingMS, feedEligible, id)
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

// ListFeed возвращает публичную обезличенную ленту находок: чужие удачные
// распознавания (is_public, проставляется в UpdateResult). user_id намеренно
// НЕ выбирается и остаётся 0 — лента анонимна, авторов не раскрываем.
func (r *QueryRepository) ListFeed(ctx context.Context, limit, offset int) ([]*model.Query, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, image_url, result, similar_items, status, processing_ms, created_at
		FROM queries
		WHERE is_public = TRUE AND hidden_from_feed = FALSE
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	queries := make([]*model.Query, 0)
	for rows.Next() {
		q := &model.Query{}
		if err := rows.Scan(
			&q.ID, &q.ImageURL, &q.Result, &q.SimilarItems,
			&q.Status, &q.ProcessingMS, &q.CreatedAt,
		); err != nil {
			return nil, err
		}
		queries = append(queries, q)
	}
	return queries, rows.Err()
}

// HideFromFeed убирает запись из публичной ленты по желанию её автора.
// Проверка user_id гарантирует, что скрыть можно только собственное фото.
func (r *QueryRepository) HideFromFeed(ctx context.Context, id, userID int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE queries SET hidden_from_feed = TRUE WHERE id = $1 AND user_id = $2
	`, id, userID)
	return err
}
