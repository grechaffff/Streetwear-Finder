package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/streetfinder/app/internal/model"
)

const (
	openRouterURL = "https://openrouter.ai/api/v1/chat/completions"
	claudeModel   = "anthropic/claude-sonnet-4-6"
)

var visionPrompt = `Ты — эксперт по визуальной идентификации streetwear-брендов. Проанализируй фото одежды и верни ТОЛЬКО валидный JSON без markdown и пояснений.

## ШАГ 1 — ИЩИ МАРКЕРЫ БРЕНДА
Последовательно проверь:
- Логотип, wordmark, надпись: расположение (центр груди / рукав / спина / левая грудь / шея), шрифт (serif/sans/script/block), цвет
- Бирка на вороте, тканая этикетка, навесная бирка — прочитай текст если видно
- Нашивка, патч, вышивка, шелкография, резиновый лого
- Карманы: тип и расположение (нагрудный / карго / кенгуру / прорезной)
- Молния: цвет, YKK или брендовый пуллер
- Силуэт: оверсайз / boxy / slim / drop-shoulder / regular
- Ткань: флис / нейлон / деним / хлопок / tech-fabric / вельвет / шерсть
- Паттерн: однотонный / графика / камуфляж / полосы / тай-дай
- Характерные детали: Supreme box logo, Stüssy script, TNF лого, Carhartt тройная строчка, Palace triangle, BAPE камуфляж, Jordan Jumpman

## ШАГ 2 — ОПРЕДЕЛИ ГРУППУ
STREETWEAR CORE: Supreme, Stüssy, Palace, BAPE, HUF, Pleasures, Awake NY, Noah NYC, ALD, Madhappy, Kith, Brain Dead, CPFM
LUXURY STREET: Off-White, Vetements, Balenciaga, Rick Owens, Maison Margiela, Acne Studios, Stone Island, C.P. Company, 1017 ALYX 9SM, Sacai
WORKWEAR/HERITAGE: Carhartt WIP, Dickies, Wrangler, Levi's, Woolrich, Columbia, Filson, Alpha Industries
OUTDOOR/GORPCORE: The North Face, Arc'teryx, Patagonia, Salomon, Mammut, Gramicci, Snow Peak, Norrøna
SPORT: Nike, Adidas, Jordan Brand, New Balance, ASICS, Puma, Reebok, Saucony, On Running
SKATE: Vans, Thrasher, Santa Cruz, Polar Skate Co., Fucking Awesome, Quasi, Spitfire, Emerica
JAPANESE: Neighborhood, Visvim, Wtaps, Undercover, CDG, Engineered Garments, Kapital, Needles, Human Made
KOREAN/ASIAN: Ader Error, Wooyoungmi, Post Archive Faction, Gentle Monster
ESSENTIALS/FOG: Fear of God, Essentials (FOG)
COLLAB-HEAVY: Travis Scott x Nike, Yeezy, Drew House, Rhude, Amiri, Chrome Hearts, Marcelo Miracles
RUSSIAN/CIS: Кошмар, Dead Dynasty, Юность, GATE31, 12storeez, Syndicate, Molodost, Свобода, Волчок, Эндорфин, Sorry I Am Not, Outlaw Moscow, Вещдок, Vне, Sputnik 1985, Fake Moscow, Anteater, Codered, Back Side, Anteater, Iriedaily Russia, Converse Russia collab
MASS MARKET: Zara, H&M, Uniqlo, Pull&Bear, ASOS

## ПРАВИЛА
- Если фото крупноплановое (кроп логотипа/детали) — сосредоточься только на видимых элементах, не ищи силуэт
- confidence_score: 90-100 = вижу логотип/бирку; 70-89 = характерные детали; 50-69 = стиль/силуэт; 30-49 = предположение; 0-29 = нельзя определить
- Если confidence_score < 50: brand = "unknown"
- Не выдумывай бренд — честный "unknown" лучше неверного угадывания
- search_query и search_queries — ТОЛЬКО на английском (для Grailed/StockX/Poizon)
- Все остальные текстовые поля — НА РУССКОМ

## ФОРМАТ — верни ТОЛЬКО этот JSON:
{
  "brand": "точное название бренда или unknown",
  "brand_confidence": "high/medium/low",
  "confidence_score": 75,
  "category": "худи/куртка/футболка/джинсы/брюки/шорты/кроссовки/кепка/сумка/жилет/кардиган/...",
  "color": "основной цвет на русском",
  "style": "streetwear/luxury-street/workwear/outdoor/sport/skate/japanese/korean/casual",
  "details": "2-3 предложения на русском: какие маркеры найдены, что помешало точному определению",
  "search_query": "самый точный запрос на английском для Grailed/StockX",
  "search_queries": ["english query 1", "english query 2", "english query 3", "english query 4", "english query 5"],
  "similar_brands": ["бренд1", "бренд2", "бренд3"],
  "market": "USA/Japan/Korea/Europe/Global/Mass-market",
  "estimated_price_range": "$XX-$XXX",
  "best_marketplaces": ["Grailed", "StockX", "GOAT", "Poizon", "Lamoda", "Farfetch"]
}`

var stylePrompt = `Бренд не удалось определить (низкая уверенность). Используй визуальные детали с фото и сгенерируй точные поисковые запросы. Верни ТОЛЬКО валидный JSON:

Правила:
- search_queries — ТОЛЬКО на английском
- style_description — НА РУССКОМ ЯЗЫКЕ
- similar_brands — названия брендов латиницей

{
  "search_queries": ["5 конкретных запросов на английском для Grailed/StockX/Poizon — стиль, силуэт, цвет, ткань, эпоха"],
  "style_description": "2-3 предложения на русском: эстетика, эпоха, вайб",
  "similar_brands": ["5-7 брендов с похожей эстетикой"],
  "best_marketplaces": ["Grailed", "StockX", "GOAT", "Poizon", "Depop", "Vinted"]
}`

type VisionService struct {
	apiKey string
	client *http.Client
}

func NewVisionService(apiKey string) *VisionService {
	return &VisionService{
		apiKey: apiKey,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

// OpenRouter request types
type orRequest struct {
	Model    string      `json:"model"`
	Messages []orMessage `json:"messages"`
}

type orMessage struct {
	Role    string      `json:"role"`
	Content []orContent `json:"content"`
}

type orContent struct {
	Type         string        `json:"type"`
	Text         string        `json:"text,omitempty"`
	ImageURL     *orImageURL   `json:"image_url,omitempty"`
	CacheControl *orCacheCtrl  `json:"cache_control,omitempty"`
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

// callAPI sends messages to the model and returns the text content.
func (s *VisionService) callAPI(ctx context.Context, messages []orMessage) (string, error) {
	payload := orRequest{Model: claudeModel, Messages: messages}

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
	req.Header.Set("HTTP-Referer", "https://streetwearfinder.online")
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

// Analyze sends a single request with prompt caching on the text part.
func (s *VisionService) Analyze(ctx context.Context, imageData []byte, mimeType string) (*model.VisionResult, error) {
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	b64 := base64.StdEncoding.EncodeToString(imageData)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, b64)

	rawJSON, err := s.callAPI(ctx, []orMessage{
		{
			Role: "user",
			Content: []orContent{
				{Type: "image_url", ImageURL: &orImageURL{URL: dataURL}},
				{
					Type:         "text",
					Text:         visionPrompt,
					CacheControl: &orCacheCtrl{Type: "ephemeral"},
				},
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

	return &result, nil
}

// AnalyzeStyle is called when confidence_score < 50.
func (s *VisionService) AnalyzeStyle(ctx context.Context, description string) (*styleResult, error) {
	rawJSON, err := s.callAPI(ctx, []orMessage{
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

	var sr styleResult
	if err := json.Unmarshal([]byte(cleanJSON(rawJSON)), &sr); err != nil {
		return nil, fmt.Errorf("parse style json (%q): %w", rawJSON, err)
	}
	return &sr, nil
}

type styleResult struct {
	SearchQueries    []string `json:"search_queries"`
	StyleDescription string   `json:"style_description"`
	SimilarBrands    []string `json:"similar_brands"`
	BestMarketplaces []string `json:"best_marketplaces"`
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	if after, ok := strings.CutPrefix(s, "```json"); ok {
		s = after
	} else if after, ok := strings.CutPrefix(s, "```"); ok {
		s = after
	}
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
