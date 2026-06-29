package model

import (
	"encoding/json"
	"time"
)

type User struct {
	ID          int64           `json:"id" db:"id"`
	TelegramID  int64           `json:"telegram_id" db:"telegram_id"`
	Username    string          `json:"username" db:"username"`
	FirstName   string          `json:"first_name" db:"first_name"`
	QueriesToday int             `json:"queries_today" db:"queries_today"`
	QueriesTotal int             `json:"queries_total" db:"queries_total"`
	Credits      int             `json:"credits" db:"credits"`
	Preferences  json.RawMessage `json:"preferences" db:"preferences"`
	Source       string          `json:"source" db:"source"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}
