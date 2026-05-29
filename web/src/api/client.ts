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

// StreamEvent — фазовое событие из SSE /image/{id}/stream.
// first_brand — момент когда после первого Vision-прохода уже известен бренд
// и можно показать его юзеру, пока на бэке идёт retry/style fallback.
export interface StreamEvent {
  phase: 'analyzing' | 'first_brand' | 'refining' | 'done' | 'failed';
  brand?: string;
  brand_hypothesis?: string;
  confidence_score?: number;
}

// streamQueryResult открывает SSE и резолвится финальным ApiQuery (после
// события phase=done или fallback на polling если SSE недоступен).
// onEvent вызывается на каждое промежуточное событие — фронт может рендерить
// частичный результат (например "Stussy detected" через 5-8с).
export function streamQueryResult(
  id: number,
  onEvent?: (ev: StreamEvent) => void,
): Promise<ApiQuery> {
  return new Promise<ApiQuery>((resolve, reject) => {
    if (!_token) {
      reject(new Error('no auth token'));
      return;
    }
    const url = `${BASE}/image/${id}/stream?token=${encodeURIComponent(_token)}`;
    const es = new EventSource(url);
    // Хард-таймаут: если бэк завис, не держим SSE бесконечно.
    const timeout = setTimeout(() => {
      es.close();
      reject(new Error('Превышено время ожидания (60с)'));
    }, 60_000);

    es.onmessage = async (msg) => {
      try {
        const ev = JSON.parse(msg.data) as StreamEvent;
        onEvent?.(ev);
        if (ev.phase === 'done') {
          es.close();
          clearTimeout(timeout);
          // Финальное состояние читаем из БД — там лежит полный VisionResult
          // с магазинами, ценами, similar_items и т.д.
          try {
            resolve(await getQueryResult(id));
          } catch (err) {
            reject(err);
          }
        } else if (ev.phase === 'failed') {
          es.close();
          clearTimeout(timeout);
          // Тоже читаем БД — фронт ожидает ApiQuery со status=failed
          try {
            resolve(await getQueryResult(id));
          } catch (err) {
            reject(err);
          }
        }
      } catch (err) {
        es.close();
        clearTimeout(timeout);
        reject(err);
      }
    };

    es.onerror = () => {
      es.close();
      clearTimeout(timeout);
      // Если SSE упал — fallback на старый polling, не ломаем юзеру flow.
      pollQueryResult(id).then(resolve).catch(reject);
    };
  });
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

// ─── Feedback / Metrics ────────────────────────────────────────────────

export type Verdict = 'correct' | 'wrong' | 'unknown';

export async function postFeedback(
  queryId: number,
  verdict: Verdict,
  realBrand?: string,
): Promise<void> {
  const res = await fetch(`${BASE}/feedback`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify({
      query_id: queryId,
      verdict,
      real_brand: (realBrand ?? '').trim(),
    }),
  });
  await throwIfNotOk(res);
}

// Fire-and-forget логирование событий. НЕ блокирует юзера, ошибки глотает —
// метрики не критичны для основного flow.
export function logEvent(
  event: string,
  target?: string,
  queryId?: number,
  meta?: Record<string, unknown>,
): void {
  void fetch(`${BASE}/metrics/event`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: JSON.stringify({
      event,
      target: target ?? '',
      query_id: queryId,
      meta: meta ?? {},
    }),
    keepalive: true, // если юзер уходит со страницы — браузер всё равно дошлёт
  }).catch(() => null);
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
  // У poizon.com нет публичного поиска для РФ — направляем юзера в Яндекс,
  // он подберёт релевантных русских посредников (OnePoint, SocialLook, Kookie и др.)
  // с искомым товаром. Лучше, чем главная страница без контекста.
  'Poizon':      q => `https://yandex.ru/search/?text=${encodeURIComponent('poizon ' + q)}`,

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

// parseRubRange разбирает строку вида "1200-2500" в [min, max] в рублях.
// Допускает разные разделители (-, –, —) и пробелы внутри чисел.
// Возвращает [0, 0] если ничего разумного не нашлось.
function parseRubRange(raw?: string): [number, number] {
  if (!raw) return [0, 0];
  const nums = raw
    .replace(/\s|₽|руб\.?/gi, '')
    .split(/[-–—]/)
    .map((s) => parseInt(s, 10))
    .filter((n) => !isNaN(n) && n > 0);
  if (nums.length === 0) return [0, 0];
  if (nums.length === 1) return [nums[0], nums[0]];
  return [nums[0], nums[1]];
}

// AVITO_GENDER_SLUG — категорийные сегменты Avito по полу. Без них Avito
// возвращает кучу мусора (авто, мебель), с ними — только одежду.
const AVITO_GENDER_SLUG: Record<string, string> = {
  'мужское':  'muzhskaya_odezhda',
  'женское':  'zhenskaya_odezhda',
  // унисекс → общая категория одежды без разделения по полу
};

// AVITO_SHOES_SLUG — на Avito обувь живёт в отдельной ветке. Если категория
// от Vision — кроссовки/обувь, лучше идти сюда, иначе в выдаче только одежда.
const AVITO_SHOES_SLUG: Record<string, string> = {
  'мужское':  'muzhskaya_obuv',
  'женское':  'zhenskaya_obuv',
};

interface StoreContext {
  category?: string;   // "худи", "кроссовки", ... от Vision
  gender?: string;     // "мужское" / "женское" / "унисекс"
  priceMin?: number;   // в рублях
  priceMax?: number;   // в рублях
}

function isShoeCategory(category?: string): boolean {
  if (!category) return false;
  return /кросс|обувь|кеды|ботин|сапог|туфл|сникер/i.test(category);
}

// buildSmartURL строит URL с учётом категории, пола и ценового фильтра.
// Для WB / Ozon / Avito возвращает оптимизированный URL, для остальных —
// падает в простой MARKETPLACE_URLS[name](query).
function buildSmartURL(name: string, query: string, ctx: StoreContext): string {
  const encQ = encodeURIComponent(query);

  if (name === 'Wildberries') {
    // WB: общий поиск + сортировка по популярности + ценовой фильтр (priceU=MIN;MAX).
    // Slug категорий WB нестабильны, поэтому полагаемся на качество запроса.
    const params = [`search=${encQ}`, 'sort=popular'];
    if (ctx.priceMin && ctx.priceMax && ctx.priceMin < ctx.priceMax) {
      params.push(`priceU=${ctx.priceMin};${ctx.priceMax}`);
    }
    return `https://www.wildberries.ru/catalog/0/search.aspx?${params.join('&')}`;
  }

  if (name === 'Ozon') {
    const params = [`text=${encQ}`, 'from_global=true'];
    if (ctx.priceMin && ctx.priceMin > 0) params.push(`price_min=${ctx.priceMin}`);
    if (ctx.priceMax && ctx.priceMax > 0) params.push(`price_max=${ctx.priceMax}`);
    return `https://www.ozon.ru/search/?${params.join('&')}`;
  }

  if (name === 'Avito') {
    // Категорийный сегмент по полу + (для кроссовок/обуви) ветка обуви.
    const isShoe = isShoeCategory(ctx.category);
    const slug =
      isShoe
        ? AVITO_SHOES_SLUG[ctx.gender ?? ''] || 'odezhda_obuv_aksessuary'
        : AVITO_GENDER_SLUG[ctx.gender ?? ''] || 'odezhda_obuv_aksessuary';
    const params = [`q=${encQ}`];
    if (ctx.priceMin && ctx.priceMin > 0) params.push(`priceMin=${ctx.priceMin}`);
    if (ctx.priceMax && ctx.priceMax > 0) params.push(`priceMax=${ctx.priceMax}`);
    return `https://www.avito.ru/rossiya/${slug}?${params.join('&')}`;
  }

  // Fallback: старая URL-схема для оригинал-площадок и глобальных.
  const urlFn = MARKETPLACE_URLS[name] ?? ((q: string) =>
    `https://www.google.com/search?q=${encodeURIComponent(q + ' ' + name)}`);
  return urlFn(query);
}

function buildStores(
  names: string[],
  price: string,
  query: string,
  ctx: StoreContext = {},
): StoreLink[] {
  return names.map((name, i) => ({
    id: `${name}-${i}`,
    name,
    type: MARKETPLACE_TYPES[name] ?? 'Маркетплейс',
    price,
    label: 'Найти',
    url: buildSmartURL(name, query, ctx),
  }));
}

// Для WB/Ozon/Avito: если бренд распознан, склеиваем "<бренд> <стилевой запрос>".
// Так на маркетплейсе сразу выпадают и реплики «в стиле Adidas», и официальные
// товары. Без бренда выдача будет слишком общей, с одним брендом — слишком узкой.
function buildDupeQuery(brand: string, styleQ: string, brandQ: string): string {
  const hasBrand = brand && brand !== 'unknown' && brand !== 'Неизвестный бренд';
  if (!hasBrand) return styleQ || brandQ || '';
  if (!styleQ) return brand;
  return `${brand} ${styleQ}`.trim();
}

// mapApiQueryToResult конвертит ответ бэка в DetectionResult для UI.
// Если задан brandOverride — используем его как бренд (юзер сказал в фидбеке
// «не то, это X»), brand_queries и dupe-запрос пересобираем под новый бренд.
export function mapApiQueryToResult(query: ApiQuery, brandOverride?: string): DetectionResult {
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
  const effectiveBrand = (brandOverride && brandOverride.trim()) || r?.brand || '';
  const category = r?.category || '';

  // Если есть override — пересобираем brand_queries из связки "<бренд> <категория>".
  // Иначе берём то что Vision сгенерил.
  const brandQueries = brandOverride
    ? [`${effectiveBrand} ${category}`.trim(), effectiveBrand].filter(Boolean)
    : (r?.brand_queries ?? []);

  const styleQueriesRU = r?.style_queries_ru ?? [];
  const priceOriginal = brandOverride
    ? '' // цена от Vision относилась к предыдущему бренду — не показываем, чтобы не врать
    : formatRubRange(r?.price_original_rub) || r?.estimated_price_range || '';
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

  const dupeQuery = buildDupeQuery(effectiveBrand, styleQ, brandQ);

  const [dupeMin, dupeMax] = parseRubRange(r?.price_dupe_rub);
  const [origMin, origMax] = parseRubRange(r?.price_original_rub);
  const ctxBase = { category: r?.category, gender: r?.gender_hint };

  const originalStores = buildStores(shopsOriginal, priceOriginal, brandQ, {
    ...ctxBase,
    priceMin: origMin,
    priceMax: origMax,
  });
  const dupeStores = buildStores(shopsDupe, priceDupe, dupeQuery, {
    ...ctxBase,
    priceMin: dupeMin,
    priceMax: dupeMax,
  });

  // Все запросы для legacy-чипов (старый UI ещё их рисует).
  const allQueries = Array.from(new Set([...styleQueriesRU, ...brandQueries, ...(r?.search_queries ?? [])]));

  // Если бренд переопределён юзером — shopsOriginal даже если был пустой,
  // включаем дефолтные RU-магазины (raw-результат от Vision был unknown → пусто).
  const finalShopsOriginal = brandOverride && shopsOriginal.length === 0
    ? ['Brandshop', 'Sneakerhead', 'Lamoda', 'Poizon']
    : shopsOriginal;
  const finalOriginalStores = brandOverride
    ? buildStores(finalShopsOriginal, '', brandQ, { ...ctxBase, priceMin: origMin, priceMax: origMax })
    : originalStores;

  return {
    brand: effectiveBrand || 'Неизвестный бренд',
    brandHypothesis: brandOverride ? '' : (r?.brand_hypothesis || ''),
    itemTitle: [r?.category, r?.color].filter(Boolean).join(', ') || '',
    category: [r?.style, r?.market].filter(Boolean).join(' · ') || '',
    confidence: confidenceScore,
    note: r?.details || '',
    // Legacy combined fields (нужны, если где-то ещё читаются)
    stores: [...finalOriginalStores, ...dupeStores],
    searchQueries: allQueries,
    // Новые dual-segment поля
    originalStores: finalOriginalStores,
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
