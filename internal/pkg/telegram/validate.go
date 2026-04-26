package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidHash = errors.New("invalid telegram hash")
var ErrExpiredData = errors.New("telegram initData expired")

type InitData struct {
	QueryID    string    `json:"query_id"`
	StartParam string    `json:"start_param"`
	User       TgUser    `json:"user"`
	AuthDate   time.Time `json:"auth_date"`
	Hash       string    `json:"hash"`
}

type TgUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

// ValidateInitData проверяет подпись Telegram initData и возвращает данные пользователя.
func ValidateInitData(rawInitData, botToken string) (*InitData, error) {
	params, err := url.ParseQuery(rawInitData)
	if err != nil {
		return nil, fmt.Errorf("parse initData: %w", err)
	}

	receivedHash := params.Get("hash")
	if receivedHash == "" {
		return nil, ErrInvalidHash
	}

	// Собираем строку для проверки (все поля кроме hash, отсортированные)
	var parts []string
	for k, v := range params {
		if k == "hash" {
			continue
		}
		parts = append(parts, k+"="+v[0])
	}
	sort.Strings(parts)
	dataCheckString := strings.Join(parts, "\n")

	// HMAC-SHA256 с ключом = HMAC("WebAppData", botToken)
	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(botToken))

	mac := hmac.New(sha256.New, secretKey.Sum(nil))
	mac.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expectedHash), []byte(receivedHash)) {
		return nil, ErrInvalidHash
	}

	// Проверяем срок действия (не старше 24 часов)
	authDateUnix, err := strconv.ParseInt(params.Get("auth_date"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse auth_date: %w", err)
	}
	authDate := time.Unix(authDateUnix, 0)
	if time.Since(authDate) > 24*time.Hour {
		return nil, ErrExpiredData
	}

	var tgUser TgUser
	if userJSON := params.Get("user"); userJSON != "" {
		if err := json.Unmarshal([]byte(userJSON), &tgUser); err != nil {
			return nil, fmt.Errorf("parse user: %w", err)
		}
	}

	return &InitData{
		QueryID:    params.Get("query_id"),
		StartParam: params.Get("start_param"),
		User:       tgUser,
		AuthDate:   authDate,
		Hash:       receivedHash,
	}, nil
}
