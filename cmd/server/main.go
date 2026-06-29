package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/streetfinder/app/internal/config"
	"github.com/streetfinder/app/internal/handler"
	"github.com/streetfinder/app/internal/middleware"
	"github.com/streetfinder/app/internal/pkg/storage"
	"github.com/streetfinder/app/internal/repository"
	"github.com/streetfinder/app/internal/service"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Postgres
	db, err := pgxpool.New(context.Background(), cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("postgres connect: %v", err)
	}
	defer db.Close()
	if err := db.Ping(context.Background()); err != nil {
		log.Fatalf("postgres ping: %v", err)
	}
	log.Println("postgres connected")

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}
	log.Println("redis connected")

	// Repositories
	userRepo := repository.NewUserRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	statsRepo := repository.NewStatsRepository(db)
	feedbackRepo := repository.NewFeedbackRepository(db)
	metricsRepo := repository.NewMetricsRepository(db)

	// JWT secret (можно вынести в конфиг)
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "change-me-in-production"
	}

	// S3 / MinIO
	s3Client, err := storage.NewS3Client(
		cfg.S3.Endpoint, cfg.S3.AccessKey, cfg.S3.SecretKey,
		cfg.S3.Bucket, cfg.S3.UseSSL, cfg.S3.PublicURL,
	)
	if err != nil {
		log.Fatalf("s3 client: %v", err)
	}
	if err := s3Client.EnsureBucket(context.Background()); err != nil {
		log.Printf("s3 ensure bucket: %v (images won't be stored)", err)
		s3Client = nil
	} else {
		log.Println("minio connected")
	}

	// Services
	visionSvc := service.NewVisionService(cfg.Claude.APIKey)
	eventHub := service.NewEventHub()
	meter := service.NewMeterService(rdb, userRepo, cfg.Server.DailyQueryLimit)

	// Handlers
	authHandler := handler.NewAuthHandler(userRepo, rdb, cfg.Telegram.BotToken, jwtSecret, cfg.Server.DailyQueryLimit)
	imageHandler := handler.NewImageHandler(queryRepo, userRepo, visionSvc, s3Client, eventHub, meter)
	billingHandler := handler.NewBillingHandler(cfg.Telegram.BotToken, cfg.Telegram.WebhookSecret != "", meter)
	historyHandler := handler.NewHistoryHandler(queryRepo)
	feedbackHandler := handler.NewFeedbackHandler(feedbackRepo, metricsRepo)
	metricsHandler := handler.NewMetricsHandler(metricsRepo)
	if cfg.Telegram.WebhookSecret == "" {
		log.Println("WARNING: TELEGRAM_WEBHOOK_SECRET не задан — webhook бота не защищён, " +
			"возможны поддельные платёжные апдейты. Задайте секрет для продакшена.")
	}
	botHandler := handler.NewBotHandler(cfg.Telegram.BotToken, cfg.Telegram.AppURL, cfg.Telegram.WebhookSecret, cfg.Telegram.OwnerID, statsRepo, userRepo)
	feedHandler := handler.NewFeedHandler(queryRepo, botHandler)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logger) // наш кастомный logger маскирует ?token=JWT в URL
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(middleware.CORS())

	r.Head("/health", func(w http.ResponseWriter, r *http.Request) {})
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	// Mini App static files at /app/
	staticDir := http.Dir("./web/dist")
	staticServer := http.StripPrefix("/app", http.FileServer(staticDir))
	r.Get("/app", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/dist/index.html")
	})
	r.Get("/app/*", func(w http.ResponseWriter, r *http.Request) {
		stripped := r.URL.Path[len("/app"):]
		if _, err := staticDir.Open(stripped); err != nil {
			http.ServeFile(w, r, "./web/dist/index.html")
			return
		}
		staticServer.ServeHTTP(w, r)
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Telegram bot webhook
		r.Post("/bot/webhook", botHandler.Webhook)

		// Публичные
		r.Post("/auth/telegram", authHandler.TelegramAuth)
		r.Post("/auth/dev", authHandler.DevAuth)

		// Защищённые
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(jwtSecret))

			r.Get("/image/{id}/result", imageHandler.GetResult)
			r.Get("/image/{id}/stream", imageHandler.Stream)
			r.Get("/history", historyHandler.List)
			r.Delete("/history/{id}", historyHandler.Delete)

			// Лента находок: публичные обезличенные распознавания других юзеров
			r.Get("/feed", feedHandler.List)
			r.Post("/feed/{id}/hide", feedHandler.Hide)
			r.Post("/feed/{id}/like", feedHandler.Like)
			r.Delete("/feed/{id}/like", feedHandler.Unlike)

			// Биллинг: баланс/паки + создание Stars-invoice
			r.Get("/billing/balance", billingHandler.Balance)
			r.Post("/billing/invoice", billingHandler.CreateInvoice)

			// Пользовательская обратная связь + продуктовые события
			r.Post("/feedback", feedbackHandler.Submit)
			r.Post("/metrics/event", metricsHandler.Log)

			// Анализ: квота считается внутри хендлера через MeterService
			// (free дневной → кредиты), за промахи слот возвращается.
			r.Post("/image/analyze", imageHandler.Analyze)
		})
	})

	if cfg.Telegram.WebhookURL != "" {
		if err := botHandler.SetWebhook(cfg.Telegram.WebhookURL); err != nil {
			log.Printf("warning: set webhook: %v", err)
		}
		if err := botHandler.SetCommands(); err != nil {
			log.Printf("warning: set commands: %v", err)
		}
	}
	go botHandler.NotifyStartup()

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	botHandler.NotifyShutdown()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	log.Println("server stopped")
}
