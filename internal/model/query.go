package model

import (
	"encoding/json"
	"strings"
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

// FeedItem — обезличенная карточка для публичной ленты находок. Намеренно НЕ
// содержит user_id (автора не раскрываем). Поля result/similar_items совпадают
// с Query, поэтому фронт переиспользует mapApiQueryToResult и экран результата.
// LikeCount/LikedByMe наполняются из таблицы feed_likes в ListFeed.
type FeedItem struct {
	ID           int64           `json:"id"`
	ImageURL     string          `json:"image_url"`
	Result       json.RawMessage `json:"result"`
	SimilarItems json.RawMessage `json:"similar_items"`
	CreatedAt    time.Time       `json:"created_at"`
	LikeCount    int             `json:"like_count"`
	LikedByMe    bool            `json:"liked_by_me"`
}

// SimilarItem — конкретный похожий товар с маркетплейса (Google Lens / WB API).
// Хранится в JSONB-колонке queries.similar_items.
type SimilarItem struct {
	ID          string `json:"id"`
	Brand       string `json:"brand"`         // источник: "Wildberries" / "Ozon" / "Avito" / "Lamoda"
	Title       string `json:"title"`         // название товара
	Price       string `json:"price"`         // отформатированная цена "1899 ₽"
	Marketplace string `json:"marketplace"`   // площадка для отображения
	ImageURL    string `json:"image_url,omitempty"` // прямая ссылка на картинку товара
	ShopURL     string `json:"shop_url,omitempty"`  // прямая ссылка на товар (deeplink)
}

type VisionResult struct {
	// ─── Базовая идентификация ──────────────────────────────────
	Brand           string `json:"brand"`
	BrandConfidence string `json:"brand_confidence"`
	ConfidenceScore int    `json:"confidence_score"` // 0-100
	// BrandHypothesis заполняется, когда уверенно сказать "это бренд X" нельзя
	// (логотип/бирка не видны), но характерные признаки указывают на конкретный
	// бренд (силуэт, фурнитура, фирменные детали). UI показывает это как
	// "возможно, это X — нужно фото бирки чтобы подтвердить".
	BrandHypothesis string `json:"brand_hypothesis,omitempty"`
	Category        string `json:"category"`
	Color           string `json:"color"`
	Style           string `json:"style"`
	Details         string `json:"details"`

	// ─── Подсказки для уточнения поиска ─────────────────────────
	GenderHint string `json:"gender_hint,omitempty"` // мужское / женское / унисекс
	SeasonHint string `json:"season_hint,omitempty"` // лето / зима / демисезон / всесезонное

	// ─── Две ветки поиска (новая dual-segment схема) ────────────
	BrandQueries   []string `json:"brand_queries,omitempty"`    // EN, для Poizon/Brandshop/Sneakerhead
	StyleQueriesRU []string `json:"style_queries_ru,omitempty"` // RU без бренда, для WB/Ozon/Avito

	// ─── Две цены в рублях ──────────────────────────────────────
	PriceOriginalRub string `json:"price_original_rub,omitempty"` // "6500-9000"
	PriceDupeRub     string `json:"price_dupe_rub,omitempty"`     // "1200-2500"

	// ─── Два блока магазинов ────────────────────────────────────
	ShopsOriginal []string `json:"shops_original,omitempty"` // Poizon, Brandshop, Sneakerhead, Lamoda
	ShopsDupe     []string `json:"shops_dupe,omitempty"`     // Wildberries, Ozon, Avito

	// ─── Похожие конкретные модели (наполняют similar_items) ───
	SimilarItems []SimilarItem `json:"similar_items,omitempty"`

	SimilarBrands []string `json:"similar_brands,omitempty"`
	Market        string   `json:"market,omitempty"`

	// ─── Legacy-поля (заполняются автоматически для старого фронта) ────
	// Не запрашиваются у модели напрямую — backfill'ятся из новых полей
	// в VisionResult.BackfillLegacy() после парсинга JSON.
	SearchQuery      string   `json:"search_query,omitempty"`
	SearchQueries    []string `json:"search_queries,omitempty"`
	EstimatedPrice   string   `json:"estimated_price_range,omitempty"`
	BestMarketplaces []string `json:"best_marketplaces,omitempty"`
	Description      string   `json:"description,omitempty"`
}

// Normalize чинит противоречия в ответе Vision: модель иногда возвращает
// brand="unknown" с confidence_score >= 50, что нелогично (если бренд неизвестен,
// уверенности по определению нет). В таких случаях принудительно понижаем
// confidence до 45, чтобы фронт перешёл на low-confidence экран, где есть
// правильная подсветка brand_hypothesis.
func (r *VisionResult) Normalize() {
	brand := strings.TrimSpace(strings.ToLower(r.Brand))
	if (brand == "" || brand == "unknown") && r.ConfidenceScore >= 50 {
		r.ConfidenceScore = 45
		r.BrandConfidence = "low"
	}
}

// BackfillLegacy заполняет старые поля (SearchQuery, SearchQueries, EstimatedPrice,
// BestMarketplaces) из новых, чтобы текущий фронт продакшена продолжал работать
// без изменений, пока мы не обновим UI под dual-segment.
func (r *VisionResult) BackfillLegacy() {
	if len(r.SearchQueries) == 0 {
		r.SearchQueries = append(r.SearchQueries, r.BrandQueries...)
	}
	if r.SearchQuery == "" && len(r.BrandQueries) > 0 {
		r.SearchQuery = r.BrandQueries[0]
	}
	if r.EstimatedPrice == "" && r.PriceOriginalRub != "" {
		r.EstimatedPrice = r.PriceOriginalRub + " ₽"
	}
	if len(r.BestMarketplaces) == 0 {
		merged := make([]string, 0, len(r.ShopsOriginal)+len(r.ShopsDupe))
		merged = append(merged, r.ShopsOriginal...)
		merged = append(merged, r.ShopsDupe...)
		r.BestMarketplaces = merged
	}
}
