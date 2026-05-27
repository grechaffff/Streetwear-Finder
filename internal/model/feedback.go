package model

import (
	"encoding/json"
	"time"
)

type Verdict string

const (
	VerdictCorrect Verdict = "correct"
	VerdictWrong   Verdict = "wrong"
	VerdictUnknown Verdict = "unknown"
)

// Feedback — пользовательская оценка распознавания на экране Result.
type Feedback struct {
	ID        int64     `json:"id"`
	QueryID   int64     `json:"query_id"`
	UserID    int64     `json:"user_id"`
	Verdict   Verdict   `json:"verdict"`
	RealBrand string    `json:"real_brand,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// MetricEvent — произвольное продуктовое событие (shop_click, share_click, ...).
type MetricEvent struct {
	ID        int64           `json:"id"`
	UserID    *int64          `json:"user_id,omitempty"`
	Event     string          `json:"event"`
	Target    string          `json:"target,omitempty"`
	QueryID   *int64          `json:"query_id,omitempty"`
	Meta      json.RawMessage `json:"meta"`
	CreatedAt time.Time       `json:"created_at"`
}
