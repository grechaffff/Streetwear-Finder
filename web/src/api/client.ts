import type {
  ApiAuthResponse,
  ApiQuery,
  ApiVisionResult,
  BrandOption,
  DetectionResult,
  StoreLink,
} from '../types';

const BASE = '/api/v1';

let _token: string | null = null;

export function setToken(token: string) {
  _token = token;
}

function authHeaders(): HeadersInit {
  return _token ? { Authorization: `Bearer ${_token}` } : {};
}

export class RateLimitError extends Error {
  constructor() { super('rate_limit'); }
}

async function throwIfNotOk(res: Response): Promise<void> {
  if (res.status === 429) throw new RateLimitError();
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText);
    throw new Error(text || `HTTP ${res.status}`);
  }
}

export async function authTelegram(initData: string): Promise<ApiAuthResponse> {
  const res = await fetch(`${BASE}/auth/telegram`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ init_data: initData }),
  });
  await throwIfNotOk(res);
  return res.json();
}

export async function authDev(): Promise<ApiAuthResponse> {
  const res = await fetch(`${BASE}/auth/dev`, { method: 'POST' });
  await throwIfNotOk(res);
  return res.json();
}

export async function analyzeImage(file: File): Promise<{ query_id: number; status: string }> {
  const form = new FormData();
  form.append('image', file);
  const res = await fetch(`${BASE}/image/analyze`, {
    method: 'POST',
    headers: authHeaders(),
    body: form,
  });
  await throwIfNotOk(res);
  return res.json();
}

export async function getQueryResult(id: number): Promise<ApiQuery> {
  const res = await fetch(`${BASE}/image/${id}/result`, {
    headers: authHeaders(),
  });
  await throwIfNotOk(res);
  return res.json();
}

export async function pollQueryResult(
  id: number,
  onTick?: () => void,
  maxAttempts = 120,
): Promise<ApiQuery> {
  for (let i = 0; i < maxAttempts; i++) {
    const query = await getQueryResult(id);
    if (query.status === 'done' || query.status === 'failed') return query;
    onTick?.();
    await new Promise<void>((r) => setTimeout(r, 1000));
  }
  throw new Error('Превышено время ожидания (2 минуты)');
}

export async function getHistory(): Promise<ApiQuery[]> {
  const res = await fetch(`${BASE}/history`, { headers: authHeaders() });
  await throwIfNotOk(res);
  return res.json();
}

export async function deleteHistoryItem(id: number): Promise<void> {
  const res = await fetch(`${BASE}/history/${id}`, {
    method: 'DELETE',
    headers: authHeaders(),
  });
  await throwIfNotOk(res);
}

export const MARKETPLACE_URLS: Record<string, (q: string) => string> = {
  // ─── RU dupe-сегмент (~70% юзеров) — искать ПОХОЖЕЕ ДЕШЕВЛЕ ───
  'Wildberries': q => `https://www.wildberries.ru/catalog/0/search.aspx?search=${encodeURIComponent(q)}`,
  'Ozon':        q => `https://www.ozon.ru/search/?text=${encodeURIComponent(q)}&from_global=true`,
  'Avito':       q => `https://www.avito.ru/rossiya/odezhda_obuv_aksessuary?q=${encodeURIComponent(q)}`,

  // ─── RU оригинал-сегмент (~30% юзеров) — искать ОРИГИНАЛ ───
  'Brandshop':   q => `https://brandshop.ru/search/?q=${encodeURIComponent(q)}`,
  'Sneakerhead': q => `https://sneakerhead.ru/search/?q=${encodeURIComponent(q)}`,
  'Lamoda':      q => `https://www.lamoda.ru/catalogsearch/result/?q=${encodeURIComponent(q)}`,
  'Poizon':      _ => `https://www.poizon.com/`,

  // ─── Глобальные (оставлены для редких случаев / истории) ───
  'Grailed':  q => `https://www.grailed.com/search?query=${encodeURIComponent(q)}`,
  'StockX':   q => `https://stockx.com/search?s=${encodeURIComponent(q)}`,
  'GOAT':     q => `https://www.goat.com/search?query=${encodeURIComponent(q)}`,
  'Farfetch': q => `https://www.farfetch.com/ru/shopping/search/items.aspx?q=${encodeURIComponent(q)}`,
  'Depop':    q => `https://www.depop.com/search/?q=${encodeURIComponent(q)}`,
  'Vinted':   q => `https://www.vinted.ru/catalog?search_text=${encodeURIComponent(q)}`,
};

const MARKETPLACE_TYPES: Record<string, StoreLink['type']> = {
  // RU dupe
  'Wildberries': 'Маркетплейс',
  'Ozon':        'Маркетплейс',
  'Avito':       'Ресейл',
  // RU оригинал
  'Brandshop':   'Маркетплейс',
  'Sneakerhead': 'Маркетплейс',
  'Lamoda':      'Маркетплейс',
  'Poizon':      'Маркетплейс',
  // Global
  'Grailed':  'Ресейл',
  'Depop':    'Ресейл',
  'Vinted':   'Ресейл',
  'StockX':   'Маркетплейс',
  'GOAT':     'Маркетплейс',
  'Farfetch': 'Маркетплейс',
};

function formatRubRange(raw?: string): string {
  if (!raw) return '';
  const trimmed = raw.trim();
  if (!trimmed) return '';
  if (trimmed.endsWith('₽') || /руб/i.test(trimmed)) return trimmed;
  return `${trimmed} ₽`;
}

function buildStores(
  names: string[],
  price: string,
  query: string,
): StoreLink[] {
  return names.map((name, i) => {
    const urlFn = MARKETPLACE_URLS[name] ?? ((q: string) =>
      `https://www.google.com/search?q=${encodeURIComponent(q + ' ' + name)}`);
    return {
      id: `${name}-${i}`,
      name,
      type: MARKETPLACE_TYPES[name] ?? 'Маркетплейс',
      price,
      label: 'Найти',
      url: urlFn(query),
    };
  });
}

export function mapApiQueryToResult(query: ApiQuery): DetectionResult {
  const r = query.result as ApiVisionResult;

  const confidenceScore =
    typeof r?.confidence_score === 'number'
      ? r.confidence_score
      : r?.brand_confidence === 'high'
        ? 85
        : r?.brand_confidence === 'medium'
          ? 60
          : 35;

  const similarBrands: BrandOption[] = (r?.similar_brands ?? []).map((name, i) => ({
    id: String(i),
    name,
    note: '',
  }));

  // ─── Dual-segment: разделяем магазины по двум дорожкам ─────────────────
  const brandQueries = r?.brand_queries ?? [];
  const styleQueriesRU = r?.style_queries_ru ?? [];
  const priceOriginal = formatRubRange(r?.price_original_rub) || r?.estimated_price_range || '';
  const priceDupe = formatRubRange(r?.price_dupe_rub);

  // Первый английский запрос для оригинал-площадок, первый русский — для WB/Ozon.
  const brandQ = brandQueries[0] || r?.search_query || r?.search_queries?.[0] || '';
  const styleQ = styleQueriesRU[0] || '';

  // Источники списков магазинов: новые поля > legacy best_marketplaces (для истории).
  const shopsOriginal = r?.shops_original
    ?? (r?.best_marketplaces ?? []).filter((m) =>
      ['Poizon', 'Brandshop', 'Sneakerhead', 'Lamoda', 'Farfetch', 'Grailed', 'StockX', 'GOAT'].includes(m));
  const shopsDupe = r?.shops_dupe
    ?? (r?.best_marketplaces ?? []).filter((m) =>
      ['Wildberries', 'Ozon', 'Avito'].includes(m));

  const originalStores = buildStores(shopsOriginal, priceOriginal, brandQ);
  const dupeStores = buildStores(shopsDupe, priceDupe, styleQ || brandQ);

  // Все запросы для legacy-чипов (старый UI ещё их рисует).
  const allQueries = Array.from(new Set([...styleQueriesRU, ...brandQueries, ...(r?.search_queries ?? [])]));

  return {
    brand: r?.brand || 'Неизвестный бренд',
    itemTitle: [r?.category, r?.color].filter(Boolean).join(', ') || '',
    category: [r?.style, r?.market].filter(Boolean).join(' · ') || '',
    confidence: confidenceScore,
    note: r?.details || '',
    // Legacy combined fields (нужны, если где-то ещё читаются)
    stores: [...originalStores, ...dupeStores],
    searchQueries: allQueries,
    // Новые dual-segment поля
    originalStores,
    dupeStores,
    brandQueries,
    styleQueriesRU,
    priceOriginal,
    priceDupe,
    similarItems: (query.similar_items ?? []).map((item) => ({
      id: item.id,
      brand: item.brand,
      title: item.title,
      price: item.price,
      reason: item.marketplace,
      imageUrl: item.image_url,
      shopUrl: item.shop_url,
    })),
    similarBrands,
  };
}
