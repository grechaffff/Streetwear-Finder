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
		       queries_today, queries_total, credits, preferences, source, created_at, updated_at
		FROM users WHERE telegram_id = $1
	`, telegramID).Scan(
		&u.ID, &u.TelegramID, &u.Username, &u.FirstName,
		&u.QueriesToday, &u.QueriesTotal, &u.Credits, &u.Preferences, &u.Source, &u.CreatedAt, &u.UpdatedAt,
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
		          queries_today, queries_total, credits, preferences, source, created_at, updated_at
	`, telegramID, username, firstName, source).Scan(
		&u.ID, &u.TelegramID, &u.Username, &u.FirstName,
		&u.QueriesToday, &u.QueriesTotal, &u.Credits, &u.Preferences, &u.Source, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

// SpendCredit атомарно списывает один кредит, если он есть. Возвращает true,
// если списание произошло (у юзера был кредит), false — если кредитов нет.
func (r *UserRepository) SpendCredit(ctx context.Context, userID int64) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE users SET credits = credits - 1, updated_at = NOW()
		WHERE id = $1 AND credits > 0
	`, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// AddCredits начисляет кредиты (покупка или возврат за неудачное распознавание).
func (r *UserRepository) AddCredits(ctx context.Context, userID int64, n int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET credits = credits + $2, updated_at = NOW() WHERE id = $1
	`, userID, n)
	return err
}

func (r *UserRepository) GetCredits(ctx context.Context, userID int64) (int, error) {
	var credits int
	err := r.db.QueryRow(ctx, `SELECT credits FROM users WHERE id = $1`, userID).Scan(&credits)
	return credits, err
}

// CreditPurchase идемпотентно проводит покупку: пишет в purchases (charge_id
// UNIQUE) и начисляет кредиты в одной транзакции. Возвращает true, если покупка
// была проведена впервые; false — если этот платёж уже учтён (повторный апдейт
// от Telegram). Так звёзды не начислят кредиты дважды.
func (r *UserRepository) CreditPurchase(ctx context.Context, userID int64, pack string, credits, stars int, chargeID string) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		INSERT INTO purchases (user_id, pack, credits, stars, charge_id)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (charge_id) DO NOTHING
	`, userID, pack, credits, stars, chargeID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil // платёж уже учтён
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users SET credits = credits + $2, updated_at = NOW() WHERE id = $1
	`, userID, credits); err != nil {
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// ListAllTelegramIDs возвращает telegram_id всех пользователей — для рассылки
// по базе бота. Пропускаем нулевые id (на всякий случай).
func (r *UserRepository) ListAllTelegramIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT telegram_id FROM users WHERE telegram_id <> 0 ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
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
