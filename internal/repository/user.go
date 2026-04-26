package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/streetfinder/app/internal/model"
)

var ErrNotFound = errors.New("not found")

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByTelegramID(ctx context.Context, telegramID int64) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(ctx, `
		SELECT id, telegram_id, username, first_name,
		       queries_today, queries_total, preferences, source, created_at, updated_at
		FROM users WHERE telegram_id = $1
	`, telegramID).Scan(
		&u.ID, &u.TelegramID, &u.Username, &u.FirstName,
		&u.QueriesToday, &u.QueriesTotal, &u.Preferences, &u.Source, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// Upsert создаёт пользователя или обновляет имя/username.
// source сохраняется только при первой регистрации — не перезаписывается при повторных входах.
func (r *UserRepository) Upsert(ctx context.Context, telegramID int64, username, firstName, source string) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (telegram_id, username, first_name, source)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (telegram_id) DO UPDATE
			SET username   = EXCLUDED.username,
			    first_name = EXCLUDED.first_name,
			    updated_at = NOW()
		RETURNING id, telegram_id, username, first_name,
		          queries_today, queries_total, preferences, source, created_at, updated_at
	`, telegramID, username, firstName, source).Scan(
		&u.ID, &u.TelegramID, &u.Username, &u.FirstName,
		&u.QueriesToday, &u.QueriesTotal, &u.Preferences, &u.Source, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

func (r *UserRepository) IncrementQueryCount(ctx context.Context, userID int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET queries_today = queries_today + 1,
		    queries_total = queries_total + 1,
		    updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}
