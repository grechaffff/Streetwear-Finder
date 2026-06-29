export type Screen =
  | 'splash'
  | 'onboarding'
  | 'home'
  | 'crop'
  | 'preview'
  | 'analyze'
  | 'result'
  | 'low-confidence'
  | 'error'
  | 'rate-limit'
  | 'history'
  | 'discovery'
  | 'buy';

export interface StoreLink {
  id: string;
  name: string;
  type: 'Маркетплейс' | 'Официальный' | 'Ресейл';
  price: string;
  label: string;
  url: string;
}

export interface SimilarItem {
  id: string;
  brand: string;
  title: string;
  price: string;
  reason: string;
  imageUrl?: string;
  shopUrl?: string;
}

export interface BrandOption {
  id: string;
  name: string;
  note: string;
}

export interface DetectionResult {
  brand: string;
  brandHypothesis: string; // "Amiri" — гипотеза, когда brand="Неизвестный бренд"
  itemTitle: string;
  category: string;
  confidence: number;
  note: string;
  // ─── Legacy combined fields (backwards compat) ───
  stores: StoreLink[];
  searchQueries: string[];
  // ─── Dual-segment split ───
  originalStores: StoreLink[];  // Poizon, Brandshop, Sneakerhead, Lamoda
  dupeStores: StoreLink[];      // Wildberries, Ozon, Avito
  brandQueries: string[];       // EN-запросы для оригинал-магазинов
  styleQueriesRU: string[];     // RU-запросы для дешёвого поиска на WB/Ozon
  priceOriginal: string;        // "6500-9000 ₽" — оригинал
  priceDupe: string;            // "1200-2500 ₽" — аналог
  similarItems: SimilarItem[];
  similarBrands: BrandOption[];
}

// API response types (from Go backend)
export interface ApiUser {
  id: number;
  telegram_id: number;
  username: string;
  first_name: string;
  queries_today: number;
  queries_total: number;
}

export interface ApiAuthResponse {
  token: string;
  user: ApiUser;
  daily_query_limit: number; // 0 = лимит отключён; UI не показывает счётчик
}

export interface ApiVisionResult {
  brand: string;
  brand_confidence: 'high' | 'medium' | 'low';
  confidence_score: number;
  brand_hypothesis?: string;
  category: string;
  color: string;
  style: string;
  details: string;
  // ─── Legacy ───
  search_query: string;
  search_queries: string[];
  similar_brands: string[];
  market: string;
  estimated_price_range: string;
  best_marketplaces: string[];
  // ─── Dual-segment поля ───
  gender_hint?: string;
  season_hint?: string;
  brand_queries?: string[];
  style_queries_ru?: string[];
  price_original_rub?: string;
  price_dupe_rub?: string;
  shops_original?: string[];
  shops_dupe?: string[];
}

export interface ApiSimilarItem {
  id: string;
  brand: string;
  title: string;
  price: string;
  image_url: string;
  shop_url: string;
  marketplace: string;
}

export interface ApiQuery {
  id: number;
  user_id: number;
  image_url: string;
  result: ApiVisionResult | Record<string, never>;
  similar_items: ApiSimilarItem[];
  status: 'pending' | 'processing' | 'done' | 'failed';
  processing_ms: number | null;
  created_at: string;
}

// ─── Биллинг (Telegram Stars) ───
export interface ApiPack {
  id: string;
  title: string;
  credits: number;
  stars: number;
}

export interface ApiBalance {
  free_remaining: number;
  free_limit: number;
  credits: number;
  packs: ApiPack[];
}

// Карточка ленты находок — обезличенный ApiQuery (без user_id) + лайки.
// result/similar_items совпадают с ApiQuery, поэтому mapApiQueryToResult
// принимает и то, и другое.
export interface ApiFeedItem {
  id: number;
  image_url: string;
  result: ApiVisionResult | Record<string, never>;
  similar_items: ApiSimilarItem[];
  created_at: string;
  like_count: number;
  liked_by_me: boolean;
}
