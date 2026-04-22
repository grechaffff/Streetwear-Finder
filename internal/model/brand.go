package model

import (
	"encoding/json"
	"time"
)

type Brand struct {
	ID        int             `json:"id" db:"id"`
	Name      string          `json:"name" db:"name"`
	Aliases   []string        `json:"aliases" db:"aliases"`
	Category  string          `json:"category" db:"category"`
	LogoURL   string          `json:"logo_url" db:"logo_url"`
	ShopLinks json.RawMessage `json:"shop_links" db:"shop_links"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
}
