# Streetwear Finder

Telegram Mini App для распознавания стритвир-брендов по фотографиям. Пользователь загружает фото одежды — получает название бренда, уровень уверенности, поисковые запросы и ссылки на маркетплейсы.

Лендинг: [streetwearfinder.org](https://streetwearfinder.org)  
Mini App: [t.me/streetwearfinder_bot](https://t.me/streetwearfinder_bot)

---

## Как это работает

```
Пользователь загружает фото
         ↓
Обработка изображения (ресайз → sharpen → контраст → JPEG 88%)
         ↓
HTTP 202: { query_id, status: "processing" }  ← мгновенный ответ
         ↓ (горутина в фоне)
Claude: один запрос — бренд, категория, детали, поисковые запросы → JSON
         ↓
confidence < 50? → Claude Style Fallback: передаёт visual details, генерирует поисковые запросы по стилю
         ↓
Сохранение в БД, статус "done"
         ↓
Фронтенд получает результат через polling
```

---

## Стек технологий

| Компонент | Технология |
|-----------|-----------|
| Backend | Go 1.25 (Chi router) |
| AI / Vision | Claude Sonnet 4.6 через OpenRouter |
| Mini App (фронтенд) | React 18 + TypeScript + Vite |
| Лендинг | React 18 + JSX + Vite |
| База данных | PostgreSQL 16 |
| Кэш | Redis 7 |
| Хранение фото | MinIO (S3-совместимый) |
| Веб-сервер | Nginx 1.26 |
| CDN / Proxy | Cloudflare (Universal SSL + Origin Cert) |
| Инфраструктура | Docker Compose |

---

## Структура проекта

```
StreetFinder/
├── cmd/server/main.go              # Точка входа: подключения, роутер, запуск
├── internal/
│   ├── config/config.go            # Конфиг из переменных окружения
│   ├── handler/
│   │   ├── auth.go                 # POST /auth/telegram, POST /auth/dev
│   │   ├── image.go                # POST /image/analyze, GET /image/:id/result
│   │   ├── history.go              # GET /history, DELETE /history/:id
│   │   └── bot.go                  # Telegram bot webhook
│   ├── middleware/
│   │   ├── auth.go                 # JWT-проверка
│   │   ├── cors.go                 # CORS для Mini App
│   │   └── ratelimit.go            # Rate limiting через Redis
│   ├── service/
│   │   ├── vision.go               # Claude Vision: single prompt + prompt caching + style fallback
│   │   └── image.go                # Валидация, ресайз, sharpen, контраст, JPEG
│   ├── repository/
│   │   ├── user.go                 # CRUD пользователей
│   │   ├── query.go                # История запросов
│   │   └── stats.go                # Статистика
│   ├── model/
│   │   ├── user.go                 # User (telegram_id, stats)
│   │   ├── query.go                # Query, QueryStatus, VisionResult
│   │   └── brand.go                # Brand (aliases, shop_links)
│   └── pkg/
│       ├── telegram/validate.go    # Валидация Telegram initData (HMAC-SHA256)
│       └── storage/s3.go           # MinIO клиент
├── web/                            # Telegram Mini App
│   ├── src/
│   │   ├── App.tsx                 # Навигация между экранами, интеграция API
│   │   ├── api/client.ts           # fetch-обёртка: auth, analyze, poll, маппинг
│   │   └── components/             # AppShell, CropScreen, ResultHero, Onboarding...
│   ├── index.html                  # Telegram WebApp SDK подключён
│   └── vite.config.js
├── landing/                        # Публичный лендинг (streetwearfinder.org)
│   ├── src/
│   │   ├── App.jsx
│   │   └── components/             # Hero, Features, HowItWorks, FAQ, Footer, Marquee
│   ├── public/
│   │   ├── sitemap.xml             # Карта сайта (5 URL: /, /about, /privacy, /terms, /contact)
│   │   ├── robots.txt              # Директивы для поисковых ботов
│   │   ├── manifest.json           # PWA manifest (apple/android signals)
│   │   ├── legal.css               # Общие стили legal-страниц
│   │   ├── about.html              # /about — о сервисе, технологии
│   │   ├── privacy.html            # /privacy — политика конфиденциальности
│   │   ├── terms.html              # /terms — условия использования
│   │   ├── contact.html            # /contact — email и Telegram-контакты
│   │   └── google5be37ae91ae2eb00.html  # Google Search Console верификация
│   └── index.html                  # SEO + Organization + WebApplication JSON-LD
├── certs/                          # CF Origin Certificate (gitignored)
│   ├── cf-origin.pem               # 15-летний cert от Cloudflare для origin
│   └── cf-origin.key               # Private key (chmod 600)
├── migrations/
│   ├── 001_users.sql
│   ├── 002_queries.sql
│   └── 003_brands.sql
├── Dockerfile                      # Multi-stage build Go приложения
├── docker-compose.yml              # Все сервисы для продакшна
├── nginx.conf                      # CF-whitelist + security headers + статика + proxy
├── IMPROVEMENTS.md                 # Дорожная карта улучшений (P0–P3)
└── .env.example                    # Шаблон переменных окружения
```

---

## Быстрый старт (локальная разработка)

### Требования

- [Go 1.25+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)

### 1. Переменные окружения

```bash
cp .env.example .env
```

Заполни `.env`:

```env
TELEGRAM_BOT_TOKEN=test_token
CLAUDE_API_KEY=sk-or-v1-...
JWT_SECRET=any-random-string-32-chars
```

### 2. Инфраструктура

```bash
docker compose up -d
```

Запускает PostgreSQL, Redis, MinIO. Миграции применяются автоматически.

### 3. Бэкенд

```bash
go run ./cmd/server
```

Сервер на `http://localhost:8080`

### 4. Mini App (фронтенд)

```bash
cd web && npm install && npm run dev
```

Открой `http://localhost:5173`

### 5. Лендинг

```bash
cd landing && npm install && npm run dev
```

Открой `http://localhost:5174`

---

## Деплой на сервер

### Требования к серверу

- Ubuntu 22.04 / 24.04
- Docker + Docker Compose
- 2 vCPU / 4 GB RAM / 60 GB SSD
- Домен на Cloudflare (DNS + proxy)
- CF Origin Certificate (15 лет, бесплатно из CF dashboard)

### Деплой новой версии

```bash
cd /opt/streetfinder
git pull origin main
docker compose restart nginx          # nginx-only изменения
docker compose up -d --build app      # если менялся Go-код или web/
```

`landing/dist` коммитится в git (билд лендинга делается локально, нужен Node).
`web/dist` собирается внутри Dockerfile, билд локально не нужен.

### Первый запуск

```bash
ssh root@YOUR_SERVER_IP
cd /opt/streetfinder
cp .env.example .env  # заполнить TELEGRAM_APP_URL=https://streetwearfinder.org/app

# Положить CF Origin Certificate
mkdir -p certs
nano certs/cf-origin.pem    # вставить блок Origin Certificate из CF dashboard
nano certs/cf-origin.key    # вставить Private Key (показывается ОДИН раз!)
chmod 600 certs/cf-origin.key

docker compose up -d --build
```

### Проверка

```bash
docker compose ps
curl -k --resolve streetwearfinder.org:443:127.0.0.1 https://streetwearfinder.org/health
# Должен вернуть {"status":"ok"}
```

---

## API

### Публичные эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/health` | Статус сервера |
| `POST` | `/api/v1/auth/telegram` | Вход через Telegram initData → JWT |
| `POST` | `/api/v1/auth/dev` | Dev-вход (только при `BOT_TOKEN=test_token`) |

### Защищённые эндпоинты (Bearer JWT)

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/api/v1/image/analyze` | Загрузка фото (multipart), запуск анализа |
| `GET` | `/api/v1/image/{id}/result` | Получение результата по ID |
| `GET` | `/api/v1/history` | История запросов пользователя |
| `DELETE` | `/api/v1/history/{id}` | Удаление записи из истории |

### Пример: анализ фото

```bash
# 1. Авторизация
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/dev | jq -r .token)

# 2. Отправка фото
QUERY_ID=$(curl -s -X POST http://localhost:8080/api/v1/image/analyze \
  -H "Authorization: Bearer $TOKEN" \
  -F "image=@photo.jpg" | jq -r .query_id)

# 3. Получение результата (через ~15-30 сек)
curl http://localhost:8080/api/v1/image/$QUERY_ID/result \
  -H "Authorization: Bearer $TOKEN"
```

### Пример ответа

```json
{
  "id": 42,
  "status": "done",
  "processing_ms": 18400,
  "result": {
    "brand": "Stüssy",
    "brand_confidence": "high",
    "confidence_score": 85,
    "category": "куртка",
    "color": "чёрный",
    "style": "streetwear",
    "details": "Фирменный script-логотип на груди слева. Нейлоновая оболочка с характерными рукавами. Молния YKK с брендированным пуллером.",
    "search_query": "Stussy nylon shell jacket black",
    "search_queries": [
      "Stussy nylon shell jacket black",
      "Stussy script logo jacket",
      "Stussy windbreaker black vintage",
      "Stussy stock jacket nylon",
      "Stussy outerwear 90s"
    ],
    "similar_brands": ["Carhartt WIP", "Supreme", "C.P. Company"],
    "market": "USA/Global",
    "estimated_price_range": "$150-$300",
    "best_marketplaces": ["Grailed", "StockX", "GOAT"]
  }
}
```

---

## Алгоритм распознавания

### Обработка изображения

1. **Валидация формата** по magic bytes — не доверяем заголовку браузера:
   - JPEG: `FF D8 FF`
   - PNG: `89 50 4E 47`
   - WebP: `RIFF...WEBP`
2. **Ресайз** до 1920px по длинной стороне через CatmullRom-интерполяцию
3. **Улучшение** для лучшего распознавания:
   - Sharpen-ядро `[0,-1,0 / -1,5,-1 / 0,-1,0]` — чёткость краёв и логотипов
   - Контраст ×1.15 — читаемость мелкого текста и бирок
4. **Конвертация** в JPEG 88%

### Распознавание через Claude Vision

**Основной запрос:** один вызов Claude Sonnet 4.6 — анализирует фото и возвращает структурированный JSON: бренд, категория, цвет, стиль, поисковые запросы, маркетплейсы, оценка цены. Статичный промт помечен `cache_control: ephemeral` — кешируется на стороне Anthropic, снижая стоимость повторных запросов на ~90%.

**Стилевой fallback** (автоматически при `confidence_score < 50`): Claude получает визуальные детали из первого ответа и генерирует 5 поисковых запросов для Grailed/StockX/Poizon + список похожих брендов по стилю.

### Шкала уверенности

| confidence_score | Значение |
|-----------------|----------|
| 90–100 | Виден логотип или бирка |
| 70–89 | Характерные детали бренда |
| 50–69 | Стиль и силуэт |
| 30–49 | Предположение |
| 0–29 | Невозможно определить |

---

## Инфраструктура и безопасность

### Cloudflare как фронт-прокси

Весь публичный трафик идёт через Cloudflare:

```
Пользователь → CF edge → nginx (origin) → app (Go) / minio / landing
                       ↑
              CF Origin Cert (15 лет)
```

**Что даёт:**
- Origin IP полностью скрыт от внешнего мира (включая reputation-системы Apple/Google)
- Cloudflare Universal SSL (wildcard cert на `*.streetwearfinder.org`)
- DDoS protection (базовый бесплатный уровень)
- HTTP/3 + Brotli + автоматический HTTPS

**CF settings:**
- SSL/TLS mode: **Full (strict)** — end-to-end шифрование
- Rocket Loader: **off** (ломает порядок Telegram WebApp SDK)
- Bot Fight Mode: **off** (блокирует UptimeRobot и Telegram WebView на iOS)

### Origin IP lockdown

`nginx.conf` принимает HTTPS только с Cloudflare IP-диапазонов:

```nginx
allow 173.245.48.0/20;
allow 103.21.244.0/22;
# ... все CF IPv4/IPv6 префиксы
deny all;
```

Прямой заход на origin IP → **HTTP 403**. Это закрывает основной вектор от reputation-систем, которые могли бы оценивать origin отдельно от CF.

`real_ip_header CF-Connecting-IP` восстанавливает настоящий IP клиента в логах и для rate-limit.

### Security headers

```
Strict-Transport-Security: max-age=31536000; includeSubDomains
X-Content-Type-Options: nosniff
Referrer-Policy: strict-origin-when-cross-origin
Permissions-Policy: camera=(self), microphone=(), geolocation=()
Cross-Origin-Opener-Policy: same-origin-allow-popups
```

### Защита от Apple Safe Browsing блокировок

Сервис распознавания стритвир-брендов попадает в категорию повышенного риска (counterfeit-detection эвристики). Чтобы избежать ложных срабатываний:

| Слой | Реализация |
|------|-----------|
| Domain reputation | Чистый `.org` без истории на проблемных IP |
| IP reputation | CF проксирование — Apple не видит origin |
| Legitimacy signals | Privacy/Terms/About/Contact страницы, реальный email |
| App signals | PWA manifest, apple-touch-icon, theme-color meta |
| Schema | JSON-LD Organization + WebApplication + contactPoint |
| Trust indicators | HSTS, security headers, valid TLS chain |
| Monitoring | Google Search Console alerts, UptimeRobot |

### Email через Cloudflare Email Routing

`support@streetwearfinder.org` форвардится на личный gmail через CF Email Routing (бесплатно). MX/SPF/DKIM прописываются автоматически.

## SEO и индексация

Лендинг + 4 legal-страницы оптимизированы для поисковых систем:

- `<title>` и `<h1>` содержат целевые фразы (Russian streetwear queries)
- `sitemap.xml` — 5 URL, зарегистрирован в Google Search Console
- `robots.txt` — открыт для всех краулеров (CF Managed Bot Rules блокируют GPTBot/CCBot)
- JSON-LD Schema.org: `Organization` + `WebApplication` + `contactPoint`
- Open Graph + Twitter Card meta для шеринга

---

## Переменные окружения

```env
# Сервер
SERVER_PORT=8080

# PostgreSQL
POSTGRES_DSN=postgres://streetfinder:streetfinder@postgres:5432/streetfinder

# Redis
REDIS_ADDR=redis:6379
REDIS_PASSWORD=
REDIS_DB=0

# MinIO S3
S3_ENDPOINT=minio:9000
S3_ACCESS_KEY=streetfinder
S3_SECRET_KEY=streetfinder123
S3_BUCKET=streetfinder
S3_USE_SSL=false

# Telegram Bot (получить у @BotFather)
TELEGRAM_BOT_TOKEN=your_bot_token
TELEGRAM_APP_URL=https://streetwearfinder.org/app
TELEGRAM_WEBHOOK_URL=https://streetwearfinder.org/api/v1/bot/webhook

# OpenRouter API (openrouter.ai)
CLAUDE_API_KEY=sk-or-v1-...

# JWT (любая случайная строка 32+ символов)
JWT_SECRET=your-secret-key
```

---

## Режимы фронтенда

**Dev-режим** (браузер без Telegram)
- Авторизация через `/auth/dev` (только если `BOT_TOKEN=test_token`)
- Если бэкенд недоступен — автоматически включается mock с тестовыми данными

**Production** (внутри Telegram)
- Авторизация через `Telegram.WebApp.initData` с HMAC-SHA256 валидацией
- Реальный upload фото + polling результата каждые 1 сек (макс 2 минуты)
- При `confidence < 50` — экран «Бренд не подтверждён» с поисковыми запросами

---

## Makefile

```bash
make run      # запустить сервер
make build    # собрать бинарник в bin/server
make up       # docker compose up -d
make down     # docker compose down
make logs     # логи docker compose
make test     # go test ./...
make tidy     # go mod tidy
```

---

## Лимиты

| Параметр | Значение |
|----------|----------|
| Макс. размер фото | 5 MB |
| Поддерживаемые форматы | JPEG, PNG, WebP |
| Таймаут анализа | 180 сек (1–2 вызова Claude) |
| Polling на фронтенде | 120 попыток × 1 сек = 2 минуты |
| Макс. разрешение | 1920px (длинная сторона) |

---

## Этапы разработки

- [x] **Этап 1** — Фундамент: Go-проект, Docker, PostgreSQL, Telegram auth, JWT
- [x] **Этап 1.5** — Фронтенд: React Mini App, API-клиент, Telegram SDK, прокси
- [x] **Этап 2** — Vision API: Claude CoT, обработка изображений, MinIO, style fallback
- [x] **Этап 3** — Лендинг: SEO, sitemap, robots.txt, Google Search Console, OG-теги
- [x] **Этап 4** — Инфраструктура: HTTPS, домен, деплой через Docker Compose
- [x] **Этап 5** — Мониторинг: UptimeRobot на `/health`, фикс iOS Mini App (`defer` на TG SDK)
- [x] **Этап 6** — Миграция на `.org` + Cloudflare: hard-cut с зафлаженного `.online`,
                  CF Universal SSL, Origin Cert, origin IP lockdown через nginx allow/deny
- [x] **Этап 7** — Legal pages: Privacy/Terms/About/Contact, PWA manifest,
                  apple-touch-icons, JSON-LD Organization, security headers
- [ ] **Этап 8** — Контент-маркетинг: блог-секция, FAQ schema, статья на VC.ru/Habr
- [ ] **Этап 9** — Бета-запуск: реальные пользователи, аналитика, оптимизация промптов

---

## Стоимость (оценка в месяц)

| Статья | Стоимость |
|--------|-----------|
| VPS (2 CPU, 4 GB RAM, 60 GB) | ~$10 |
| Claude API через OpenRouter | ~$20–40 |
| Домен | ~$7/год |
| **Итого** | **~$30–50/мес** |
