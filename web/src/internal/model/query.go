package model

import (
	"encoding/json"
	"time"
)

type QueryStatus string

const (
	StatusPending    QueryStatus = "pending"
	StatusProcessing QueryStatus = "processing"
	StatusDone       QueryStatus = "done"
	StatusFailed     QueryStatus = "failed"
)

type Query struct {
	ID           int64           `json:"id" db:"id"`
	UserID       int64           `json:"user_id" db:"user_id"`
	ImageURL     string          `json:"image_url" db:"image_url"`
	Result       json.RawMessage `json:"result" db:"result"`
	SimilarItems json.RawMessage `json:"similar_items" db:"similar_items"`
	Status       QueryStatus     `json:"status" db:"status"`
	ProcessingMS *int            `json:"processing_ms" db:"processing_ms"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

type VisionResult struct {
	Brand            string   `json:"brand"`
	BrandConfidence  string   `json:"brand_confidence"`
	ConfidenceScore  int      `json:"confidence_score"` // 0-100
	Category         string   `json:"category"`
	Color            string   `json:"color"`
	Style            string   `json:"style"`
	Details          string   `json:"details"`
	SearchQuery      string   `json:"search_query"`
	SearchQueries    []string `json:"search_queries"`   // до 5 альтернативных запросов
	SimilarBrands    []string `json:"similar_brands"`
	Market           string   `json:"market"`           // USA/Japan/Korea/Europe/Global
	EstimatedPrice   string   `json:"estimated_price_range"`
	BestMarketplaces []string `json:"best_marketplaces"`
	Description      string   `json:"description,omitempty"` // CoT Stage 1 visual description
}
