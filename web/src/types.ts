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
  | 'history';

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
  itemTitle: string;
  category: string;
  confidence: number;
  note: string;
  stores: StoreLink[];
  searchQueries: string[];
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
}

export interface ApiVisionResult {
  brand: string;
  brand_confidence: 'high' | 'medium' | 'low';
  confidence_score: number;
  category: string;
  color: string;
  style: string;
  details: string;
  search_query: string;
  search_queries: string[];
  similar_brands: string[];
  market: string;
  estimated_price_range: string;
  best_marketplaces: string[];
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
