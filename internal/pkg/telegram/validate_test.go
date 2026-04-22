package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"
)

const testBotToken = "test_bot_token_123"

func buildInitData(userID int64, username string, botToken string, authDate time.Time) string {
	params := url.Values{}
	params.Set("query_id", "AAHdF6IQAAAAAN0XohDhrOrc")
	params.Set("user", fmt.Sprintf(`{"id":%d,"first_name":"Test","last_name":"User","username":"%s"}`, userID, username))
	params.Set("auth_date", fmt.Sprintf("%d", authDate.Unix()))

	var parts []string
	for k, v := range params {
		parts = append(parts, k+"="+v[0])
	}
	sort.Strings(parts)
	dataCheckString := strings.Join(parts, "\n")

	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(botToken))
	mac := hmac.New(sha256.New, secretKey.Sum(nil))
	mac.Write([]byte(dataCheckString))
	hash := hex.EncodeToString(mac.Sum(nil))

	params.Set("hash", hash)
	return params.Encode()
}

func TestValidateInitData_Valid(t *testing.T) {
	initData := buildInitData(123456, "testuser", testBotToken, time.Now())
	result, err := ValidateInitData(initData, testBotToken)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result.User.ID != 123456 {
		t.Errorf("expected user ID 123456, got %d", result.User.ID)
	}
	if result.User.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", result.User.Username)
	}
}

func TestValidateInitData_WrongToken(t *testing.T) {
	initData := buildInitData(123456, "testuser", "wrong_token", time.Now())
	_, err := ValidateInitData(initData, testBotToken)
	if err != ErrInvalidHash {
		t.Errorf("expected ErrInvalidHash, got: %v", err)
	}
}

func TestValidateInitData_Expired(t *testing.T) {
	old := time.Now().Add(-25 * time.Hour)
	initData := buildInitData(123456, "testuser", testBotToken, old)
	_, err := ValidateInitData(initData, testBotToken)
	if err != ErrExpiredData {
		t.Errorf("expected ErrExpiredData, got: %v", err)
	}
}

func TestValidateInitData_MissingHash(t *testing.T) {
	params := url.Values{}
	params.Set("auth_date", fmt.Sprintf("%d", time.Now().Unix()))
	params.Set("user", `{"id":1}`)
	_, err := ValidateInitData(params.Encode(), testBotToken)
	if err != ErrInvalidHash {
		t.Errorf("expected ErrInvalidHash, got: %v", err)
	}
}

func TestValidateInitData_TamperedData(t *testing.T) {
	initData := buildInitData(123456, "testuser", testBotToken, time.Now())

	// Подменяем user_id после подписания
	params, _ := url.ParseQuery(initData)
	params.Set("user", `{"id":999999,"first_name":"Hacker","username":"hacker"}`)
	tampered := params.Encode()

	_, err := ValidateInitData(tampered, testBotToken)
	if err != ErrInvalidHash {
		t.Errorf("expected ErrInvalidHash for tampered data, got: %v", err)
	}
}
