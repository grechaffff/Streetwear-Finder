package middleware

import (
	"log"
	"net/http"
	"strings"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// Logger — замена chimiddleware.Logger с redact'ом чувствительных query-
// параметров. Дефолтный chi-logger печатает полный URL, включая ?token=JWT
// (через который EventSource авторизуется в SSE), а это — утечка сессионных
// токенов в логи сервера. Здесь мы маскируем известные ключи (token, access).
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		path := r.URL.Path
		if r.URL.RawQuery != "" {
			path = path + "?" + redactQuery(r.URL.RawQuery)
		}

		log.Printf("%s %s %s %d %dB %s",
			r.Method, path, r.Proto,
			ww.Status(), ww.BytesWritten(),
			time.Since(start),
		)
	})
}

// redactQuery маскирует значения чувствительных query-параметров. Не парсит
// URL заново (что было бы дорого) — линейный проход по строке.
func redactQuery(raw string) string {
	parts := strings.Split(raw, "&")
	for i, p := range parts {
		eq := strings.IndexByte(p, '=')
		if eq < 0 {
			continue
		}
		key := p[:eq]
		switch strings.ToLower(key) {
		case "token", "access_token", "jwt", "api_key":
			parts[i] = key + "=REDACTED"
		}
	}
	return strings.Join(parts, "&")
}
