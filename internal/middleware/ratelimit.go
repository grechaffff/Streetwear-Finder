package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimit ограничивает количество запросов на пользователя в сутки.
// limit <= 0 — лимит отключён (для dev / тестов).
func RateLimit(rdb *redis.Client, limit int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limit <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			userID, ok := GetUserID(r)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			key := fmt.Sprintf("ratelimit:%d:%s", userID, time.Now().Format("2006-01-02"))
			count, err := rdb.Incr(context.Background(), key).Result()
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			if count == 1 {
				rdb.Expire(context.Background(), key, 25*time.Hour)
			}
			if count > int64(limit) {
				http.Error(w, "daily limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
