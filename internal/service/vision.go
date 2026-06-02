package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/streetfinder/app/internal/model"
)

const openRouterURL = "https://openrouter.ai/api/v1/chat/completions"

// modelFast / modelDeep — модели за OpenRouter, конфигурируются через env чтобы
// A/B-тестить провайдеров без редеплоя. Дефолты — текущая прод-конфигурация на
// Claude (Sonnet для основного прохода, Opus для borderline-escalation).
// Для проверки Gemini:
//   VISION_MODEL_FAST=google/gemini-2.5-flash
//   VISION_MODEL_DEEP=google/gemini-2.5-pro
// Откат — снять переменные и рестарт. cache_control в payload остаётся, но для
// не-Anthropic провайдеров OpenRouter его молча игнорирует.
var (
	modelFast = envOr("VISION_MODEL_FAST", "anthropic/claude-sonnet-4-6")
	modelDeep = envOr("VISION_MODEL_DEEP", "anthropic/claude-opus-4.7")
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// visionPrompt — основной промпт. Фокус ТОЛЬКО на распознавании и поисковых
// запросах. Магазины, цены, маркет — НЕ просим у модели: они подставляются на
// бэке из catalog.go. Это экономит ~150 output-токенов (2-4 секунды) и
// убирает галлюцинации цен.
var visionPrompt = `Эксперт по streetwear и одежде для СНГ. Проанализируй фото, верни ТОЛЬКО JSON.

## ЕСЛИ НА ФОТО НЕСКОЛЬКО ПРЕДМЕТОВ ОДЕЖДЫ
Выбери ОДИН главный — приоритет: (1) предмет с самым видимым логотипом/биркой,
(2) самый крупный/центральный в кадре, (3) верхняя одежда важнее низа. Анализируй
только его. В details коротко упомяни что на фото были и другие вещи.
ВЕРНИ ОДИН JSON-ОБЪЕКТ, НЕ МАССИВ. Никаких [{...}, {...}] — только {...}.

## ИДЕНТИФИКАЦИЯ БРЕНДА
Ищи маркеры по приоритету: логотип/wordmark (расположение, шрифт) → бирка на вороте → нашивка/патч/принт → силуэт и крой → характерные детали (Supreme box logo, Stüssy script, TNF лого, Carhartt тройная строчка, Palace triangle, BAPE камуфляж, Jordan Jumpman, Corteiz Alcatraz).

Группы брендов (для контекста):
- STREETWEAR: Supreme, Stüssy, Palace, BAPE, HUF, Kith, Corteiz, Trapstar, Fear of God, Essentials, Drew House, ASSC, Patta, Aimé Leon Dore
- LUXURY: Off-White, Balenciaga, Rick Owens, Margiela, Stone Island, C.P. Company, Sacai, Acne, Jacquemus, Loewe, Gucci, Prada, LV, Dior, Burberry, Moncler
- LUXURY-STREET: Rhude, Chrome Hearts, Amiri, Vetements, Heron Preston, A Cold Wall, Y-3
- WORKWEAR: Carhartt WIP, Dickies, Levi's
- OUTDOOR: The North Face, Arc'teryx, Patagonia, Salomon, Gramicci, Columbia, Snow Peak
- SPORT: Nike, Adidas, Jordan, New Balance, ASICS, Puma, Converse, Vans, Onitsuka Tiger
- JAPANESE: Neighborhood, Visvim, Wtaps, Undercover, CDG, Kapital, Human Made, Junya Watanabe
- COLLABS: Travis Scott × Nike, Yeezy, Drew House
- RUSSIAN/CIS: Кошмар, Юность, Volchok, Anteater, Codered, Sputnik 1985, Outlaw Moscow
- MASS: Zara, H&M, Uniqlo, Pull&Bear, Bershka

## УВЕРЕННОСТЬ — СТРОГИЕ ПРАВИЛА
- 90-100: видна бирка/логотип
- 70-89: характерные детали
- 50-69: только стиль/силуэт
- < 50: brand = "unknown", brand_queries = []

ОБЯЗАТЕЛЬНО:
1. Если brand = "unknown" → confidence_score ВСЕГДА < 50 (например 35). Не 50, не 70 — точно < 50.
2. Если confidence_score >= 50 → brand НЕ МОЖЕТ быть "unknown", укажи конкретное название бренда латиницей.
3. brand_confidence ("high"/"medium"/"low") должен соответствовать confidence_score (high = 80+, medium = 60-79, low < 60).

Не выдумывай бренд — "unknown" лучше неверного угадывания.

## ГИПОТЕЗА БРЕНДА (поле brand_hypothesis)
Когда логотип/бирка не видны, НО ты видишь характерные признаки, которые
сильно указывают на конкретный бренд (бордовые лампасы Amiri, оранжевая
подкладка Stone Island, шарк-фейс BAPE, шеврон Off-White) — поставь
предположение в brand_hypothesis (одно название латиницей). brand остаётся
"unknown" (нет читаемого маркера). Если гипотезы нет — пустая строка.

## ЗАПРОСЫ

### brand_queries (EN, 2-3 шт) — для Poizon/Brandshop
Точные брендовые: "Stussy basic stock logo hoodie black", "Nike Tech Fleece full zip black".
Если brand = "unknown" → [].

### style_queries_ru (RU, 3-4 шт) — для Wildberries/Ozon/Avito — ВСЕГДА заполнять
5-7 слов, БЕЗ названия бренда. Структура: категория + пол + цвет/принт + материал/силуэт.
Хорошие примеры:
- "худи мужское оверсайз чёрное плотный хлопок"
- "ветровка водоотталкивающая мужская чёрная карманы карго"
- "кроссовки мужские белые низкие толстая подошва"
Избегай общих фраз ("мужская одежда", "стильная куртка") — выдача WB будет мусорной.

## ЯЗЫК
brand — латиница (кроме русских брендов: Юность, Кошмар — кириллицей).
category — одно из: худи / толстовка / футболка / лонгслив / рубашка / куртка / ветровка / пуховик / штаны / джинсы / шорты / кроссовки / ботинки / кепка / шапка / сумка.
style — одно из: streetwear / luxury / workwear / outdoor / sport / casual.
Остальные текстовые поля — русский.

## ФОРМАТ — верни ТОЛЬКО этот JSON:
{
  "brand": "название или unknown",
  "brand_confidence": "high/medium/low",
  "confidence_score": 75,
  "brand_hypothesis": "предположение или пустая строка",
  "category": "худи",
  "color": "чёрный",
  "style": "streetwear",
  "gender_hint": "мужское/женское/унисекс",
  "details": "2-3 предложения на русском: что определило бренд или что помешало",
  "brand_queries": ["EN query 1", "EN query 2"],
  "style_queries_ru": ["русский запрос 1", "русский запрос 2", "русский запрос 3"],
  "similar_brands": ["бренд1", "бренд2", "бренд3"]
}`

// brandFocusPrompt — second-pass промпт для пограничной уверенности (30 ≤ score < 60).
// Первый проход не разглядел бренд, но и не сказал «точно unknown» — есть шанс
// что детали (бирка, нашивка, фурнитура) были упущены. Этот промпт явно
// фокусирует модель на бренд-маркерах. Сохраняет тот же JSON-формат, чтобы
// можно было заменить им исходный результат.
var brandFocusPrompt = `Это ВТОРОЙ проход анализа. Первый проход не определил бренд с уверенностью.

ЗАДАЧА: внимательно изучи фото ИМЕННО на предмет бренд-маркеров, которые могли быть упущены.

ЕСЛИ НА ФОТО НЕСКОЛЬКО ПРЕДМЕТОВ — фокусируйся на ОДНОМ главном (тот же приоритет:
видимый логотип > центр кадра > верх). Верни ОДИН JSON-объект, не массив.

ИЩИ ПО ПРИОРИТЕТУ:
1. Бирка на вороте (внутри): прочитай текст на тканой этикетке
2. Навесная бирка / ярлык: производитель, состав, артикул
3. Нашивка / патч на рукаве, груди, спине (даже мелкая)
4. Шелкография / вышивка лого (контур логотипа)
5. Резиновый или металлический патч/лейбл
6. Уникальная фурнитура: YKK молнии, фирменные кнопки, шнурки с лого
7. Подкладка с принтом / логотипом (если видна)
8. Характерные конструктивные детали:
   - Carhartt: тройная строчка, контрастная подкладка
   - Stone Island: компас на рукаве, бадж
   - C.P. Company: goggle hood
   - BAPE: shark face, камуфляж APE
   - Stüssy: script шрифт, double S
   - Supreme: красный box logo
   - Palace: triangle ferg
   - The North Face: половинный купол
   - Nike: swoosh, tech-fleece структура
   - Adidas: три полоски, trefoil
   - Patagonia: горный лого
   - Arc'teryx: археоптерикс

ЕСЛИ ПРИ ВНИМАТЕЛЬНОМ ОСМОТРЕ БРЕНД НЕ НАЙДЁН — обязательно ОБА условия:
  brand = "unknown" И confidence_score < 50.
НЕ ВЫДУМЫВАЙ бренд, лучше честный unknown чем неверная догадка.

ЕСЛИ НАЙДЁН — brand = название бренда И confidence_score >= 50 (70-89 если видны
детали, 90+ если читается бирка/логотип). brand="unknown" с confidence>=50 — запрещено.

ВАЖНО: если читаемого маркера нет, но характерные признаки явно указывают на
конкретный бренд (бордовые лампасы Amiri, оранжевая подкладка Stone Island,
шарк-фейс BAPE, шеврон Off-White, тройная строчка Carhartt) — заполни поле
brand_hypothesis (одно название латиницей). brand при этом остаётся
"unknown" — это просто гипотеза для подсказки юзеру "возможно X, переснимай
бирку чтобы подтвердить". Если никакой гипотезы нет — пустая строка.

ВЕРНИ ТОЛЬКО валидный JSON, без markdown-обёрток и пояснений вокруг.
Формат такой же, как в первом анализе (цены/магазины НЕ нужны — заполнятся на бэке):
{
  "brand": "название или unknown",
  "brand_confidence": "high/medium/low",
  "confidence_score": 75,
  "brand_hypothesis": "предположение или пустая строка",
  "category": "худи",
  "color": "чёрный",
  "style": "streetwear",
  "gender_hint": "мужское",
  "details": "что было дополнительно замечено при втором проходе",
  "brand_queries": ["EN query 1", "EN query 2"],
  "style_queries_ru": ["RU запрос 1", "RU запрос 2", "RU запрос 3"],
  "similar_brands": ["..."]
}`

// stylePrompt — fallback когда confidence_score < 50.
// Бренд не определён, фокус на RU-запросах под WB/Ozon.
var stylePrompt = `Бренд не определён. Дай RU-запросы для WB/Ozon/Avito по визуалу. Только JSON:
{
  "style_queries_ru": ["русский запрос 1", "русский запрос 2", "русский запрос 3"],
  "price_dupe_rub": "1200-2500",
  "shops_dupe": ["Wildberries", "Ozon", "Avito"],
  "similar_brands": ["3-5 похожих брендов латиницей"],
  "style_description": "2-3 предложения на русском: эстетика и вайб"
}
Правила: style_queries_ru — 5-7 слов, без брендов, структура "категория + пол + цвет/принт + материал".`

type VisionService struct {
	apiKey string
	client *http.Client
}

func NewVisionService(apiKey string) *VisionService {
	log.Printf("vision: fast=%s deep=%s", modelFast, modelDeep)
	return &VisionService{
		apiKey: apiKey,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

// OpenRouter request types
type orRequest struct {
	Model          string         `json:"model"`
	Messages       []orMessage    `json:"messages"`
	ResponseFormat *orRespFormat  `json:"response_format,omitempty"`
}

// orRespFormat — OpenAI-style guarantee валидного JSON в ответе. На Claude
// через OpenRouter это инструктирует модель префиксить ответ с "{" и не
// оборачивать в markdown — убирает наш cleanJSON-костыль и parse errors.
type orRespFormat struct {
	Type string `json:"type"` // "json_object"
}

type orMessage struct {
	Role    string      `json:"role"`
	Content []orContent `json:"content"`
}

type orContent struct {
	Type         string       `json:"type"`
	Text         string       `json:"text,omitempty"`
	ImageURL     *orImageURL  `json:"image_url,omitempty"`
	CacheControl *orCacheCtrl `json:"cache_control,omitempty"`
}

type orImageURL struct {
	URL string `json:"url"`
}

type orCacheCtrl struct {
	Type string `json:"type"`
}

type orResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error,omitempty"`
}

// callAPI отправляет запрос в OpenRouter. model можно переопределить per-call
// (Sonnet для основного прохода, Opus для escalation). response_format: json_object
// инструктирует модель вернуть валидный JSON без markdown-обёрток.
func (s *VisionService) callAPI(ctx context.Context, model string, messages []orMessage) (string, error) {
	payload := orRequest{
		Model:          model,
		Messages:       messages,
		ResponseFormat: &orRespFormat{Type: "json_object"},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openRouterURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://streetwearfinder.org")
	req.Header.Set("X-Title", "Streetwear Finder")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call openrouter: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var orResp orResponse
	if err := json.Unmarshal(respBytes, &orResp); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}

	if orResp.Error != nil {
		return "", fmt.Errorf("api error %d: %s", orResp.Error.Code, orResp.Error.Message)
	}
	if len(orResp.Choices) == 0 {
		return "", fmt.Errorf("empty choices in response")
	}

	return orResp.Choices[0].Message.Content, nil
}

// Analyze — основной проход на модели modelFast (дёшево, быстро).
func (s *VisionService) Analyze(ctx context.Context, imageData []byte, mimeType string) (*model.VisionResult, error) {
	return s.analyzeWithPrompt(ctx, modelFast, imageData, mimeType, visionPrompt)
}

// AnalyzeBrandFocus — escalation на modelDeep для borderline-кейсов. Тяжелее и
// дороже основной модели, но точнее на мелких маркерах (бирка, шелкография).
// Запускается из runVision только когда первый проход вернул confidence 30-59 И
// бренда нет в catalog — то есть когда есть реальный шанс что-то спасти.
func (s *VisionService) AnalyzeBrandFocus(ctx context.Context, imageData []byte, mimeType string) (*model.VisionResult, error) {
	return s.analyzeWithPrompt(ctx, modelDeep, imageData, mimeType, brandFocusPrompt)
}

func (s *VisionService) analyzeWithPrompt(ctx context.Context, model_ string, imageData []byte, mimeType, prompt string) (*model.VisionResult, error) {
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	b64 := base64.StdEncoding.EncodeToString(imageData)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, b64)

	// Порядок text → image критичен для prompt caching: cache_control стоит на
	// тексте, поэтому префикс (текст промпта) кешируется на 5 минут. Картинка
	// идёт после — она уникальна на каждый запрос, кеш не инвалидируется.
	// При обратном порядке (image → text) префикс содержал бы изменчивую
	// картинку → кеш бы не работал.
	rawJSON, err := s.callAPI(ctx, model_, []orMessage{
		{
			Role: "user",
			Content: []orContent{
				{
					Type:         "text",
					Text:         prompt,
					CacheControl: &orCacheCtrl{Type: "ephemeral"},
				},
				{Type: "image_url", ImageURL: &orImageURL{URL: dataURL}},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("vision api: %w", err)
	}

	var result model.VisionResult
	if err := json.Unmarshal([]byte(cleanJSON(rawJSON)), &result); err != nil {
		return nil, fmt.Errorf("parse vision json (%q): %w", rawJSON, err)
	}

	result.Normalize()
	// BackfillLegacy НЕ вызываем здесь — её зовёт runVision после EnrichResult,
	// чтобы legacy-поля (best_marketplaces, estimated_price) получили данные
	// из каталога, а не пустые строки от ужатого промпта.
	return &result, nil
}

// StyleResult — выход AnalyzeStyle. Бренда нет, поэтому фокус на dupe-сегменте.
type StyleResult struct {
	StyleQueriesRU   []string `json:"style_queries_ru"`
	PriceDupeRub     string   `json:"price_dupe_rub"`
	ShopsDupe        []string `json:"shops_dupe"`
	SimilarBrands    []string `json:"similar_brands"`
	StyleDescription string   `json:"style_description"`
}

// AnalyzeStyle is called when confidence_score < 50. Используем modelFast — бренда
// нет, точное узнавание уже не задача, и слать сюда deep-модель смысла нет.
func (s *VisionService) AnalyzeStyle(ctx context.Context, description string) (*StyleResult, error) {
	rawJSON, err := s.callAPI(ctx, modelFast, []orMessage{
		{
			Role: "user",
			Content: []orContent{
				{
					Type:         "text",
					Text:         stylePrompt,
					CacheControl: &orCacheCtrl{Type: "ephemeral"},
				},
				{
					Type: "text",
					Text: "Визуальные детали с фото:\n" + description,
				},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("style fallback: %w", err)
	}

	var sr StyleResult
	if err := json.Unmarshal([]byte(cleanJSON(rawJSON)), &sr); err != nil {
		return nil, fmt.Errorf("parse style json (%q): %w", rawJSON, err)
	}
	return &sr, nil
}

// cleanJSON извлекает валидный JSON-объект из ответа модели. Модель иногда
// добавляет:
//   - markdown wrapper ```json ... ```
//   - комментарий-объяснение до или после JSON ("⚠️ Вывод второго прохода: ...")
//   - вложенные backticks внутри текста
//   - массив объектов [{...}, {...}], если на фото несколько шмоток —
//     даже когда промпт явно просит ОДИН объект
//
// Стратегия: сначала срезаем известный markdown. Если на верхнем уровне
// массив — извлекаем первый сбалансированный {...}-объект (вернём главную
// вещь, остальные дропнем). Иначе берём подстроку от первой '{' до последней
// '}', чтобы получить объект целиком даже если вокруг него болтается текст.
func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)

	// Массив верхнего уровня — типичный случай для мульти-айтем фото.
	// Берём первый {...}-объект, сбалансированный по фигурным скобкам.
	if strings.HasPrefix(s, "[") {
		if obj := firstJSONObject(s); obj != "" {
			return obj
		}
	}

	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

// firstJSONObject возвращает первый сбалансированный JSON-объект из строки —
// игнорирует фигурные скобки внутри строковых литералов (и эскейпы в них).
// Используется для извлечения главного айтема из массива-ответа модели.
func firstJSONObject(s string) string {
	start := strings.Index(s, "{")
	if start < 0 {
		return ""
	}
	depth := 0
	inStr := false
	esc := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if esc {
			esc = false
			continue
		}
		if c == '\\' && inStr {
			esc = true
			continue
		}
		if c == '"' {
			inStr = !inStr
			continue
		}
		if inStr {
			continue
		}
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return ""
}
