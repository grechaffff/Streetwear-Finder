import { useEffect, useRef, useState } from 'react';
import { AppShell } from './components/AppShell';
import { Onboarding } from './components/Onboarding';
import { UploadCard } from './components/UploadCard';
import { CropScreen } from './components/CropScreen';
import { Accordion } from './components/Accordion';
import { FeedbackSection } from './components/FeedbackSection';
import { ResultHero } from './components/ResultHero';
import { SimilarItemCard } from './components/SimilarItemCard';
import { StoreCard } from './components/StoreCard';
import { analysisSteps, mockResult, onboardingSlides } from './data/mock';
import {
  authTelegram,
  authDev,
  analyzeImage,
  streamQueryResult,
  mapApiQueryToResult,
  getHistory,
  deleteHistoryItem,
  getFeed,
  likeFeedItem,
  unlikeFeedItem,
  getBalance,
  createInvoice,
  setToken,
  RateLimitError,
  postFeedback,
  logEvent,
} from './api/client';
import { hapticLight, hapticSuccess, shareToTelegram } from './lib/tg';
import type { ApiFeedItem, ApiPack, ApiQuery, DetectionResult, Screen } from './types';

declare global {
  interface Window {
    Telegram?: {
      WebApp?: {
        initData: string;
        ready(): void;
        expand(): void;
        openTelegramLink(url: string): void;
        openLink?(url: string, opts?: { try_instant_view?: boolean }): void;
        openInvoice?(url: string, callback?: (status: 'paid' | 'cancelled' | 'failed' | 'pending') => void): void;
        HapticFeedback?: {
          impactOccurred?(style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft'): void;
          notificationOccurred?(type: 'error' | 'success' | 'warning'): void;
        };
      };
    };
  }
}

export default function App() {
  const [screen, setScreen] = useState<Screen>(() => {
    try { return localStorage.getItem('sf_onboarding_done') ? 'home' : 'splash'; }
    catch { return 'splash'; }
  });
  const [onboardingIndex, setOnboardingIndex] = useState(0);
  const [imageUrl, setImageUrl] = useState<string>('');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [isSimilarOpen, setIsSimilarOpen] = useState(false);
  const [isBrandsOpen, setIsBrandsOpen] = useState(false);
  const [result, setResult] = useState<DetectionResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [copied, setCopied] = useState(false);
  const [elapsedSec, setElapsedSec] = useState(0);
  const [history, setHistory] = useState<ApiQuery[]>([]);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [feed, setFeed] = useState<ApiFeedItem[]>([]);
  const [feedLoading, setFeedLoading] = useState(false);
  const [feedHasMore, setFeedHasMore] = useState(true);
  // feedLoadingRef — синхронный замок против двойной подгрузки: события скролла
  // сыпятся быстрее, чем обновляется state, поэтому полагаемся на ref, а не на
  // useState.
  const feedLoadingRef = useRef(false);
  // feedPreview — несколько находок для полосы «Сейчас находят» под результатом.
  // Это главный вход в ленту: живые миниатюры конвертят сильно лучше кнопки.
  const [feedPreview, setFeedPreview] = useState<ApiFeedItem[]>([]);
  // fromFeed — открыли результат из ленты находок. Влияет на кнопку «назад»
  // (вернуться в ленту, а не на главный) и скрывает блок фидбэка (фото чужое).
  const [fromFeed, setFromFeed] = useState(false);
  const [authLoading, setAuthLoading] = useState(true);
  const [authError, setAuthError] = useState(false);
  const [fromHistory, setFromHistory] = useState(false);
  const [dailyLimit, setDailyLimit] = useState(0); // free-лимит/день (0 = безлимит)
  const [freeRemaining, setFreeRemaining] = useState(0);
  const [credits, setCredits] = useState(0);
  const [packs, setPacks] = useState<ApiPack[]>([]);
  const [isAnalyzing, setIsAnalyzing] = useState(false);
  // previewBrand — бренд из первого Vision-прохода, приходит через SSE на
  // 5-8 секунде. Юзер видит "Stussy найдено ✓" пока бэк дорабатывает retry/style.
  const [previewBrand, setPreviewBrand] = useState<string>('');
  const [toastMsg, setToastMsg] = useState<string | null>(null);
  const [selectedQuery, setSelectedQuery] = useState<string>('');
  // lastQuery нужен чтобы при «✗ не то» с указанным брендом локально
  // пересобрать результат через mapApiQueryToResult(query, brandOverride).
  const [lastQuery, setLastQuery] = useState<ApiQuery | null>(null);
  const [feedbackSubmitted, setFeedbackSubmitted] = useState(false);

  const shareResult = (brand: string, category: string, confidence: number) => {
    hapticLight();
    logEvent('share_click', undefined, lastQuery?.id, { brand });
    const itemName = category ? `${brand} (${category})` : brand;
    const text =
      brand && brand !== 'unknown' && brand !== 'Неизвестный бренд'
        ? `🔍 Нашёл ${itemName} через @streetwearfinder_bot\nУверенность: ${confidence}%\n\nЗакинь фото — и узнаешь любой бренд по картинке 👇`
        : `🔍 Кидаю фото в @streetwearfinder_bot — он находит бренд и где купить.\nПопробуй сам 👇`;
    shareToTelegram('https://t.me/streetwearfinder_bot', text);
  };

  const handleFeedbackCorrect = () => {
    if (!lastQuery) return;
    setFeedbackSubmitted(true);
    postFeedback(lastQuery.id, 'correct').catch(() => null);
    showToast('Спасибо за оценку');
  };

  const handleFeedbackWrong = (realBrand: string) => {
    if (!lastQuery) return;
    setFeedbackSubmitted(true);
    postFeedback(lastQuery.id, 'wrong', realBrand).catch(() => null);

    // Если юзер подсказал реальный бренд — локально пересобираем результат
    // с новым brand. URLs магазинов перестроятся под этот бренд автоматически.
    if (realBrand && realBrand.trim().length >= 2) {
      const rebuilt = mapApiQueryToResult(lastQuery, realBrand.trim());
      setResult(rebuilt);
      showToast(`Обновили под ${realBrand.trim()}`);
    } else {
      showToast('Спасибо — учтём в работе');
    }
  };

  const showToast = (msg: string) => {
    setToastMsg(msg);
    setTimeout(() => setToastMsg(null), 2000);
  };

  const copySearchQuery = (query: string) => {
    setSelectedQuery(query);
    hapticLight();
    navigator.clipboard.writeText(query).then(() => {
      setCopied(true);
      showToast('Скопировано в буфер');
      setTimeout(() => setCopied(false), 2000);
    });
  };

  // dev-only: переключатель сценария для превью без фото
  const [devMode, setDevMode] = useState<'success' | 'low'>('success');
  // true = нет бэкенда, показываем мок
  const [useMock, setUseMock] = useState(false);

  const galleryInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);

  // Auth on mount: Telegram → dev endpoint → fallback mock
  useEffect(() => {
    const tg = window.Telegram?.WebApp;
    tg?.ready();
    tg?.expand();

    const timeout = setTimeout(() => {
      setAuthLoading(false);
      setAuthError(true);
    }, 10000);

    const applyAuth = (resp: {
      token: string;
      user: { queries_today: number };
      daily_query_limit?: number;
    }) => {
      clearTimeout(timeout);
      setToken(resp.token);
      setDailyLimit(resp.daily_query_limit ?? 0);
      setAuthLoading(false);
      void refreshBalance(); // точные free_remaining/кредиты/паки
    };

    const onFail = () => {
      clearTimeout(timeout);
      setUseMock(true);
      setAuthLoading(false);
    };

    if (tg?.initData) {
      authTelegram(tg.initData)
        .then(applyAuth)
        .catch(() => authDev().then(applyAuth).catch(onFail));
    } else {
      authDev().then(applyAuth).catch(onFail);
    }

    return () => clearTimeout(timeout);
  }, []);

  // Blob URL cleanup
  useEffect(() => {
    return () => {
      if (imageUrl.startsWith('blob:')) URL.revokeObjectURL(imageUrl);
    };
  }, [imageUrl]);

  // Счётчик секунд на экране анализа
  useEffect(() => {
    if (screen !== 'analyze') return;
    const interval = setInterval(() => setElapsedSec((s) => s + 1), 1000);
    return () => clearInterval(interval);
  }, [screen]);

  useEffect(() => {
    setSelectedQuery(result?.searchQueries[0] ?? '');
  }, [result]);

  // Подгружаем превью ленты, когда юзер впервые попадает на экран результата.
  // Один раз за сессию; если бэкенда нет (mock) — тихо пропускаем, полосы не
  // будет.
  useEffect(() => {
    if ((screen === 'result' || screen === 'low-confidence') && feedPreview.length === 0) {
      getFeed(8, 0).then((items) => setFeedPreview(items ?? [])).catch(() => undefined);
    }
  }, [screen, feedPreview.length]);

  const stepProgress = screen === 'analyze' ? Math.min(90, Math.round(elapsedSec * 2.5)) : 0;

  const pickImage = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;
    if (imageUrl.startsWith('blob:')) URL.revokeObjectURL(imageUrl);
    setSelectedFile(file);
    setImageUrl(URL.createObjectURL(file));
    setScreen('crop');
    event.target.value = '';
  };

  const handleCropDone = (croppedFile: File) => {
    if (imageUrl.startsWith('blob:')) URL.revokeObjectURL(imageUrl);
    setSelectedFile(croppedFile);
    setImageUrl(URL.createObjectURL(croppedFile));
    setScreen('preview');
  };

  const handleCropSkip = () => {
    setScreen('preview');
  };

  const startAnalysis = async () => {
    setIsAnalyzing(true);
    setElapsedSec(0);
    setPreviewBrand('');
    setScreen('analyze');

    // Fallback мок — только если бэкенд недоступен
    if (useMock) {
      await new Promise<void>((r) => setTimeout(r, 1800));
      setResult(devMode === 'success' ? mockResult : { ...mockResult, confidence: 28 });
      setScreen(devMode === 'success' ? 'result' : 'low-confidence');
      setIsAnalyzing(false);
      return;
    }

    if (!selectedFile) {
      setErrorMsg('Файл не выбран');
      setScreen('error');
      setIsAnalyzing(false);
      return;
    }

    try {
      const { query_id } = await analyzeImage(selectedFile);
      const query = await streamQueryResult(query_id, (ev) => {
        // first_brand приходит через 5-8с после старта — это бренд из первого
        // Sonnet-прохода. Показываем юзеру сразу, пока на бэке retry/style.
        if (ev.phase === 'first_brand' && ev.brand && ev.brand !== 'unknown') {
          setPreviewBrand(ev.brand);
        }
      });

      if (query.status === 'failed') {
        void refreshBalance(); // слот вернулся на бэке — обновим счётчик
        setErrorMsg('Сервер не смог обработать изображение');
        setScreen('error');
        return;
      }

      const mapped = mapApiQueryToResult(query);
      setResult(mapped);
      setLastQuery(query);
      setFeedbackSubmitted(false);
      setFromHistory(false);
      void refreshBalance(); // точный остаток (с учётом возврата за промах)
      if (mapped.confidence >= 50) hapticSuccess();
      setScreen(mapped.confidence < 50 ? 'low-confidence' : 'result');
    } catch (err) {
      if (err instanceof RateLimitError) {
        void refreshBalance();
        setScreen('buy');
        return;
      }
      void refreshBalance();
      setErrorMsg(err instanceof Error ? err.message : 'Неизвестная ошибка');
      setScreen('error');
    } finally {
      setIsAnalyzing(false);
    }
  };

  const resetFlow = () => {
    setScreen('home');
    setImageUrl('');
    setSelectedFile(null);
    setResult(null);
    setErrorMsg('');
    setIsBrandsOpen(false);
    setIsSimilarOpen(false);
    setFromHistory(false);
    setFromFeed(false);
  };

  const activeResult = result ?? mockResult;

  // ─── Screens ───────────────────────────────────────────────────────────────

  const renderSplash = () => (
    <AppShell>
      <section className="splash-card">
        <img className="brand-mark" src="/logo.png" alt="Streetwear Finder" />
        <p className="eyebrow">Telegram Mini App</p>
        <h1>Streetwear Finder</h1>
        <p>
          Распознавай бренды по фото, открывай похожие вещи и переходи туда, где можно купить.
        </p>
        <button className="primary-button" type="button" onClick={() => setScreen('onboarding')}>
          Начать
        </button>
        <span className="legal-line">Вход через Telegram без отдельной регистрации</span>
      </section>
    </AppShell>
  );

  const renderOnboarding = () => (
    <AppShell title="Streetwear Finder" subtitle="Как это работает">
      <Onboarding
        title={onboardingSlides[onboardingIndex].title}
        text={onboardingSlides[onboardingIndex].text}
        index={onboardingIndex}
        total={onboardingSlides.length}
        onSkip={() => { localStorage.setItem('sf_onboarding_done', '1'); setScreen('home'); }}
        onNext={() => {
          if (onboardingIndex === onboardingSlides.length - 1) {
            localStorage.setItem('sf_onboarding_done', '1');
            setScreen('home');
            return;
          }
          setOnboardingIndex((prev) => prev + 1);
        }}
      />
    </AppShell>
  );

  const openHistory = async () => {
    setHistory([]);
    setHistoryLoading(true);
    setScreen('history');
    try {
      const items = await getHistory();
      setHistory(items ?? []);
    } catch {
      setHistory([]);
    } finally {
      setHistoryLoading(false);
    }
  };

  const FEED_PAGE = 24;

  const refreshBalance = async () => {
    try {
      const b = await getBalance();
      setDailyLimit(b.free_limit);
      setFreeRemaining(b.free_remaining);
      setCredits(b.credits);
      setPacks(b.packs ?? []);
    } catch {
      // нет бэкенда (mock) — просто не показываем счётчик
    }
  };

  const buyPack = async (pack: ApiPack) => {
    hapticLight();
    logEvent('buy_click', pack.id);
    try {
      const { invoice_link } = await createInvoice(pack.id);
      const tg = window.Telegram?.WebApp;
      if (tg?.openInvoice) {
        tg.openInvoice(invoice_link, (status) => {
          if (status === 'paid') {
            hapticSuccess();
            showToast('Оплата прошла — начисляем распознавания');
            setScreen('home');
            // Крединг идёт асинхронно через webhook — опросим баланс несколько
            // раз, чтобы поймать момент начисления.
            void refreshBalance();
            setTimeout(() => void refreshBalance(), 1500);
            setTimeout(() => void refreshBalance(), 4000);
          }
        });
      } else {
        showToast('Оплата доступна только внутри Telegram');
      }
    } catch {
      showToast('Не удалось создать счёт');
    }
  };

  const openDiscovery = async () => {
    logEvent('feed_open');
    setFeedLoading(true);
    setFeed([]);
    setFeedHasMore(true);
    feedLoadingRef.current = false;
    setScreen('discovery');
    try {
      const items = await getFeed(FEED_PAGE, 0);
      setFeed(items ?? []);
      setFeedHasMore((items?.length ?? 0) === FEED_PAGE);
    } catch {
      setFeed([]);
      setFeedHasMore(false);
    } finally {
      setFeedLoading(false);
    }
  };

  // loadMoreFeed подтягивает следующую страницу ленты и дописывает её в конец.
  // Дедуп по id на клиенте — на случай если между запросами добавились новые
  // распознавания и offset-пагинация чуть сдвинулась. Стоп, когда сервер вернул
  // меньше страницы (бренды кончились).
  const loadMoreFeed = async () => {
    if (feedLoadingRef.current || !feedHasMore) return;
    feedLoadingRef.current = true;
    try {
      const items = await getFeed(FEED_PAGE, feed.length);
      setFeed((prev) => {
        const seen = new Set(prev.map((f) => f.id));
        const fresh = (items ?? []).filter((f) => !seen.has(f.id));
        return [...prev, ...fresh];
      });
      setFeedHasMore((items?.length ?? 0) === FEED_PAGE);
    } catch {
      // сеть моргнула — не помечаем конец, дадим повторить на следующем скролле
    } finally {
      feedLoadingRef.current = false;
    }
  };

  // handleFeedScroll — догружаем за ~1.5 экрана до конца, чтобы переход был
  // бесшовным и юзер не упирался в пустоту.
  const handleFeedScroll = (e: React.UIEvent<HTMLDivElement>) => {
    const el = e.currentTarget;
    if (el.scrollHeight - el.scrollTop - el.clientHeight < el.clientHeight * 1.5) {
      loadMoreFeed();
    }
  };

  // toggleLike — лайк/анлайк находки. Оптимистично обновляем счётчик локально,
  // запрос уходит fire-and-forget.
  const toggleLike = (item: ApiFeedItem) => {
    hapticLight();
    const nextLiked = !item.liked_by_me;
    if (nextLiked) likeFeedItem(item.id); else unlikeFeedItem(item.id);
    logEvent(nextLiked ? 'feed_like' : 'feed_unlike', undefined, item.id);
    setFeed((prev) => prev.map((f) =>
      f.id === item.id
        ? { ...f, liked_by_me: nextLiked, like_count: Math.max(0, f.like_count + (nextLiked ? 1 : -1)) }
        : f));
  };

  // openFeedItem — открыть чужую находку из ленты в обычном экране результата.
  // fromFeed=true: назад вернёт в ленту, блок фидбэка скрыт (фото не наше).
  const openFeedItem = (item: ApiFeedItem) => {
    logEvent('feed_item_open', undefined, item.id);
    const mapped = mapApiQueryToResult(item);
    const imgSrc = item.image_url
      && !item.image_url.startsWith('local://')
      && !item.image_url.includes('minio:')
      ? item.image_url : '';
    setResult(mapped);
    setImageUrl(imgSrc);
    setLastQuery(null);
    setFromHistory(false);
    setFromFeed(true);
    setScreen(mapped.confidence < 50 ? 'low-confidence' : 'result');
  };

  const renderHome = () => (
    <AppShell
      title="Streetwear Finder"
      subtitle="Найди бренд по фото"
      rightSlot={
        <div className="header-actions">
          <button className="ghost-icon-button" type="button" onClick={openDiscovery} aria-label="Лента находок">
            🔥
          </button>
          <button className="ghost-icon-button" type="button" onClick={openHistory} aria-label="История">
            ☰
          </button>
        </div>
      }
    >
      <UploadCard
        onGalleryPick={() => galleryInputRef.current?.click()}
        onCameraPick={() => cameraInputRef.current?.click()}
        freeRemaining={freeRemaining}
        freeLimit={dailyLimit}
        credits={credits}
        onBuy={() => setScreen('buy')}
      />

      <button type="button" className="discovery-cta" onClick={openDiscovery}>
        <div className="discovery-cta-copy">
          <p className="eyebrow">Лента находок</p>
          <h3>🔥 Что находят прямо сейчас</h3>
          <p>Листай бренды и луки, которые распознают другие</p>
        </div>
        <span className="discovery-cta-arrow">→</span>
      </button>

      <section className="feature-grid">
        <article className="info-card">
          <p className="eyebrow">Что умеет</p>
          <h3>Бренд и категория</h3>
          <p>Показываем вероятный бренд, тип вещи и процент уверенности распознавания.</p>
        </article>
        <article className="info-card">
          <p className="eyebrow">Полезно сразу</p>
          <h3>Где купить</h3>
          <p>Маркетплейсы, официальные магазины и ресейл-платформы в одном блоке.</p>
        </article>
        <article className="info-card">
          <p className="eyebrow">На случай сомнений</p>
          <h3>Похожие вещи</h3>
          <p>Даже если бренд не найден точно, пользователь увидит похожие модели и бренды.</p>
        </article>
      </section>

      <section className="tips-card">
        <div>
          <p className="eyebrow">Подсказка</p>
          <h3>Для лучшей точности</h3>
        </div>
        <ul>
          <li>Снимай вещь прямо, без сильного наклона.</li>
          <li>Покажи логотип, принт, ярлык или молнию.</li>
          <li>Избегай сильного размытия и темных кадров.</li>
        </ul>
      </section>
    </AppShell>
  );

  const renderPreview = () => (
    <AppShell title="Streetwear Finder" subtitle="Фото готово" onBack={() => setScreen('home')}>
      <section className="preview-card">
        <div className="preview-image-shell">
          {imageUrl
            ? <img src={imageUrl} alt="Предпросмотр" className="preview-image" />
            : <div className="image-placeholder">PHOTO</div>}
        </div>
        <p className="preview-title">Проверь изображение и запусти анализ</p>
        <p className="preview-text">Чем лучше видны детали, тем точнее результат.</p>

        {/* Переключатель сценария — только если бэкенд недоступен */}
        {useMock && (
          <div className="mode-switcher">
            <button
              type="button"
              className={devMode === 'success' ? 'mode-pill active' : 'mode-pill'}
              onClick={() => setDevMode('success')}
            >
              Успешный сценарий
            </button>
            <button
              type="button"
              className={devMode === 'low' ? 'mode-pill active' : 'mode-pill'}
              onClick={() => setDevMode('low')}
            >
              Низкая точность
            </button>
          </div>
        )}

        <div className="actions-stack">
          <button className="primary-button" type="button" onClick={startAnalysis} disabled={isAnalyzing}>
            {isAnalyzing ? <span className="btn-spinner" /> : 'Распознать'}
          </button>
          <button className="secondary-button" type="button" onClick={() => setScreen('home')} disabled={isAnalyzing}>
            Выбрать другое фото
          </button>
        </div>
      </section>
    </AppShell>
  );

  const renderAnalyze = () => (
    <AppShell title="Streetwear Finder" subtitle="Ищем совпадения">
      <section className="analyze-card">
        <div className="preview-image-shell compact">
          {imageUrl
            ? <img src={imageUrl} alt="Загруженная вещь" className="preview-image" />
            : <div className="image-placeholder">PHOTO</div>}
        </div>
        <div className="progress-shell">
          <div className="progress-bar" style={{ width: `${stepProgress}%` }} />
        </div>
        <p className="analyze-timer">
          {previewBrand
            ? `Найдено: ${previewBrand} · подбираем магазины...`
            : `Анализируем... ${elapsedSec}с`}
        </p>
        <div className="analysis-list">
          {analysisSteps.map((step, index) => {
            // После first_brand первые 2 шага точно сделаны, подсвечиваем 3-й.
            const activeUpTo = previewBrand ? 3 : 2;
            return (
              <div key={step} className={index < activeUpTo ? 'analysis-item active' : 'analysis-item'}>
                <span>{index + 1}</span>
                <p>{step}</p>
              </div>
            );
          })}
        </div>
      </section>
    </AppShell>
  );

  // renderFeedPreview — горизонтальная полоса реальных находок под результатом.
  // Главный вход в ленту: контент видно сразу. Тап по карточке или «Все»
  // открывает полноэкранную ленту. Не показываем внутри самой ленты (fromFeed)
  // и пока превью не загрузилось.
  const renderFeedPreview = () => {
    if (fromFeed || feedPreview.length === 0) return null;
    return (
      <section className="feed-preview">
        <div className="section-heading">
          <div>
            <p className="eyebrow">Лента находок</p>
            <h3>🔥 Сейчас находят</h3>
          </div>
          <button className="feed-preview-all" type="button" onClick={openDiscovery}>
            Все →
          </button>
        </div>
        <div className="feed-preview-row">
          {feedPreview.map((item) => {
            const r = item.result as import('./types').ApiVisionResult | null;
            const brand = r?.brand && r.brand !== 'unknown' ? r.brand : 'Бренд';
            const price = r?.price_dupe_rub || r?.price_original_rub || '';
            const imgSrc = item.image_url
              && !item.image_url.startsWith('local://')
              && !item.image_url.includes('minio:')
              ? item.image_url : '';
            return (
              <button key={item.id} className="feed-preview-card" type="button" onClick={openDiscovery}>
                <div className="feed-preview-img-shell">
                  {imgSrc
                    ? <img src={imgSrc} alt={brand} className="feed-preview-img" loading="lazy" onError={(e) => { (e.currentTarget as HTMLImageElement).style.visibility = 'hidden'; }} />
                    : <div className="feed-preview-ph">{brand.slice(0, 2).toUpperCase()}</div>}
                  {item.like_count > 0 && (
                    <span className="feed-preview-like">❤️ {item.like_count}</span>
                  )}
                  <div className="feed-preview-info">
                    <span className="feed-preview-brand">{brand}</span>
                    {price && <span className="feed-preview-price">≈ {price} ₽</span>}
                  </div>
                </div>
              </button>
            );
          })}
        </div>
      </section>
    );
  };

  const renderResult = () => (
    <AppShell title="Streetwear Finder" subtitle="Совпадение найдено" onBack={() => fromFeed ? setScreen('discovery') : fromHistory ? setScreen('history') : resetFlow()}>
      <ResultHero
        imageUrl={imageUrl}
        brand={activeResult.brand}
        title={activeResult.itemTitle}
        category={activeResult.category}
        confidence={activeResult.confidence}
        note={activeResult.note}
      />

      {!fromHistory && !fromFeed && lastQuery && !feedbackSubmitted && (
        <FeedbackSection
          brand={activeResult.brand}
          brandHypothesis={activeResult.brandHypothesis}
          similarBrands={activeResult.similarBrands}
          onCorrect={handleFeedbackCorrect}
          onWrong={handleFeedbackWrong}
        />
      )}

      {activeResult.dupeStores.length > 0 && (
        <section className="stores-section">
          <div className="section-heading">
            <div>
              <p className="eyebrow">Похожее дешевле</p>
              <h3>На маркетплейсах РФ</h3>
            </div>
            {activeResult.priceDupe && <span className="price-tag">≈ {activeResult.priceDupe}</span>}
          </div>
          <div className="stores-grid">
            {activeResult.dupeStores.map((store) => (
              <StoreCard key={store.id} store={store} queryId={lastQuery?.id} />
            ))}
          </div>
        </section>
      )}

      {renderFeedPreview()}

      {activeResult.originalStores.length > 0 && (
        <section className="stores-section">
          <div className="section-heading">
            <div>
              <p className="eyebrow">Оригинал</p>
              <h3>Через посредников и бутики</h3>
            </div>
            {activeResult.priceOriginal && <span className="price-tag">≈ {activeResult.priceOriginal}</span>}
          </div>
          <div className="stores-grid">
            {activeResult.originalStores.map((store) => (
              <StoreCard key={store.id} store={store} queryId={lastQuery?.id} />
            ))}
          </div>
        </section>
      )}

      {activeResult.styleQueriesRU.length > 0 && (
        <section className="search-queries-section">
          <div className="section-heading">
            <div>
              <p className="eyebrow">Свой поиск на WB/Ozon</p>
              <h3>Готовые запросы</h3>
            </div>
          </div>
          <div className="search-chip-list">
            {activeResult.styleQueriesRU.map((q, i) => (
              <button
                key={i}
                type="button"
                className={`search-chip${q === selectedQuery ? ' search-chip--active' : ''}`}
                onClick={() => copySearchQuery(q)}
              >
                <span className="search-chip-text">{q}</span>
                <span className="search-chip-icon">⎘</span>
              </button>
            ))}
          </div>
        </section>
      )}

      {activeResult.similarItems.length > 0 && (
        <Accordion
          title="Похожие вещи"
          subtitle="Скрыто по умолчанию, чтобы не перегружать экран"
          isOpen={isSimilarOpen}
          onToggle={() => setIsSimilarOpen((prev) => !prev)}
        >
          <div className="similar-list">
            {activeResult.similarItems.map((item) => (
              <SimilarItemCard key={item.id} item={item} queryId={lastQuery?.id} />
            ))}
          </div>
        </Accordion>
      )}

      {activeResult.similarBrands.length > 0 && (
        <Accordion
          title="Похожие бренды"
          subtitle="Полезно, если нужен похожий визуальный код"
          isOpen={isBrandsOpen}
          onToggle={() => setIsBrandsOpen((prev) => !prev)}
        >
          <div className="brand-chip-list">
            {activeResult.similarBrands.map((brand) => (
              <article className="brand-chip-card" key={brand.id}>
                <strong>{brand.name}</strong>
                <p>{brand.note}</p>
              </article>
            ))}
          </div>
        </Accordion>
      )}

      <div className="actions-stack">
        <button className="primary-button" type="button" onClick={resetFlow}>
          Загрузить ещё фото
        </button>
        <button
          className="share-button"
          type="button"
          onClick={() => shareResult(activeResult.brand, activeResult.itemTitle, activeResult.confidence)}
        >
          ✈️ Поделиться в Telegram
        </button>
      </div>
    </AppShell>
  );

  const renderDiscovery = () => {
    if (feedLoading) {
      return (
        <AppShell title="Streetwear Finder" subtitle="Лента находок" onBack={() => setScreen('home')}>
          <section className="error-card">
            <p style={{ textAlign: 'center', color: 'var(--text-secondary)', margin: 0 }}>
              Загружаем ленту...
            </p>
          </section>
        </AppShell>
      );
    }

    if (feed.length === 0) {
      return (
        <AppShell title="Streetwear Finder" subtitle="Лента находок" onBack={() => setScreen('home')}>
          <section className="error-card">
            <div className="error-icon">○</div>
            <h2>Лента пока пустая</h2>
            <p>Здесь появятся удачные находки — бренды, которые распознали другие. Загрузи фото и стань первым.</p>
            <div className="actions-stack" style={{ marginTop: 20 }}>
              <button className="primary-button" type="button" onClick={() => setScreen('home')}>
                Распознать вещь
              </button>
            </div>
          </section>
        </AppShell>
      );
    }

    // Полноэкранная вертикальная лента со scroll-snap: один бренд = один экран,
    // свайп вниз листает к следующему. Рендерим вне AppShell, чтобы занять весь
    // вьюпорт без верхней панели — иммерсивно, как в коротких видео.
    return (
      <div className="feed-screen" onScroll={handleFeedScroll}>
        <button className="feed-back" type="button" onClick={() => setScreen('home')} aria-label="Назад">
          ←
        </button>

        {feed.map((item, index) => {
          const r = item.result as import('./types').ApiVisionResult | null;
          const brand = r?.brand && r.brand !== 'unknown' ? r.brand : 'Бренд';
          const category = r?.category || '';
          const color = r?.color || '';
          const confidence = r?.confidence_score ?? 0;
          const price = r?.price_dupe_rub || r?.price_original_rub || '';
          const imgSrc = item.image_url
            && !item.image_url.startsWith('local://')
            && !item.image_url.includes('minio:')
            ? item.image_url : '';
          const meta = [category, color].filter(Boolean).join(' · ');

          return (
            <article key={item.id} className="feed-slide">
              {/* Размытый backdrop из той же картинки — закрывает поля у
                  непрямоугольных фото, чтобы экран не выглядел пустым. */}
              {imgSrc && (
                <div className="feed-slide-bg" style={{ backgroundImage: `url(${imgSrc})` }} />
              )}
              <div className="feed-slide-media">
                {imgSrc ? (
                  <img
                    src={imgSrc}
                    alt={brand}
                    className="feed-slide-img"
                    loading="lazy"
                    onError={(e) => { (e.currentTarget as HTMLImageElement).style.visibility = 'hidden'; }}
                  />
                ) : (
                  <div className="feed-slide-fallback">{brand.slice(0, 2).toUpperCase()}</div>
                )}
              </div>

              <div className="feed-actions">
                <button
                  className={`feed-like${item.liked_by_me ? ' feed-like--on' : ''}`}
                  type="button"
                  onClick={() => toggleLike(item)}
                  aria-label={item.liked_by_me ? 'Убрать лайк' : 'Нравится'}
                >
                  <span className="feed-like-heart">{item.liked_by_me ? '❤️' : '🤍'}</span>
                  {item.like_count > 0 && <span className="feed-like-count">{item.like_count}</span>}
                </button>
              </div>

              <div className="feed-slide-overlay">
                <div className="feed-slide-meta">
                  <span className="feed-slide-conf">🔥 {confidence}%</span>
                  {meta && <span className="feed-slide-cat">{meta}</span>}
                </div>
                <h2 className="feed-slide-brand">{brand}</h2>
                {price && <p className="feed-slide-price">от ≈ {price} ₽</p>}
                <button
                  className="feed-slide-cta"
                  type="button"
                  onClick={() => openFeedItem(item)}
                >
                  Подробнее и где купить <span aria-hidden>→</span>
                </button>
              </div>

              {index === 0 && feed.length > 1 && (
                <div className="feed-swipe-hint">Листай вверх ↑</div>
              )}
            </article>
          );
        })}

        {!feedHasMore && (
          <article className="feed-slide feed-slide--end">
            <div className="feed-end">
              <div className="feed-end-icon">✓</div>
              <h2>Это все находки</h2>
              <p>Ты просмотрел всю ленту. Загляни позже — появятся новые бренды.</p>
              <div className="actions-stack" style={{ marginTop: 20 }}>
                <button className="primary-button" type="button" onClick={() => setScreen('home')}>
                  Распознать свою вещь
                </button>
              </div>
            </div>
          </article>
        )}
      </div>
    );
  };

  const renderLowConfidence = () => (
    <AppShell title="Streetwear Finder" subtitle="Бренд не подтверждён" onBack={() => fromFeed ? setScreen('discovery') : fromHistory ? setScreen('history') : resetFlow()}>
      <section className="low-confidence-card">
        <div className="warning-badge">Низкая точность</div>
        <h2>Не удалось точно определить бренд</h2>
        <p>
          Мы нашли похожий стиль и похожие вещи, но не подтвердили бренд с высокой уверенностью.
        </p>
        {activeResult.brandHypothesis && (
          <div className="brand-hypothesis hypothesis-callout">
            <span className="hypothesis-label">Возможно это</span>
            <strong>{activeResult.brandHypothesis}</strong>
            <p className="hypothesis-hint">
              Признаки указывают на этот бренд, но логотип/бирка не читаются. Сфоткай бирку или
              нашивку крупно — и мы подтвердим точно.
            </p>
          </div>
        )}
        <div className="tips-card tight">
          <div>
            <p className="eyebrow">Как улучшить результат</p>
            <h3>Что можно прислать дополнительно</h3>
          </div>
          <ul>
            <li>Крупный кадр логотипа, вышивки или принта.</li>
            <li>Фото ярлыка, бирки или молнии.</li>
            <li>Снимок без затемнения и сильного размытия.</li>
          </ul>
        </div>
      </section>

      {!fromHistory && !fromFeed && lastQuery && !feedbackSubmitted && (
        <FeedbackSection
          brand={activeResult.brand}
          brandHypothesis={activeResult.brandHypothesis}
          similarBrands={activeResult.similarBrands}
          onCorrect={handleFeedbackCorrect}
          onWrong={handleFeedbackWrong}
        />
      )}

      {activeResult.dupeStores.length > 0 && (
        <section className="stores-section">
          <div className="section-heading">
            <div>
              <p className="eyebrow">По стилю</p>
              <h3>Похожее на WB / Ozon</h3>
            </div>
            {activeResult.priceDupe && <span className="price-tag">≈ {activeResult.priceDupe}</span>}
          </div>
          <div className="stores-grid">
            {activeResult.dupeStores.map((store) => (
              <StoreCard key={store.id} store={store} queryId={lastQuery?.id} />
            ))}
          </div>
        </section>
      )}

      {renderFeedPreview()}

      {activeResult.styleQueriesRU.length > 0 && (
        <section className="search-queries-section">
          <div className="section-heading">
            <div>
              <p className="eyebrow">Поиск похожего стиля</p>
              <h3>Готовые запросы</h3>
            </div>
          </div>
          <div className="search-chip-list">
            {activeResult.styleQueriesRU.map((q, i) => (
              <button
                key={i}
                type="button"
                className={`search-chip${q === selectedQuery ? ' search-chip--active' : ''}`}
                onClick={() => copySearchQuery(q)}
              >
                <span className="search-chip-text">{q}</span>
                <span className="search-chip-icon">⎘</span>
              </button>
            ))}
          </div>
        </section>
      )}

      {activeResult.similarItems.length > 0 && (
        <Accordion
          title="Посмотреть похожие вещи"
          subtitle="Показываем полезные аналоги даже без точного бренда"
          isOpen
          onToggle={() => undefined}
        >
          <div className="similar-list">
            {activeResult.similarItems.map((item) => (
              <SimilarItemCard key={item.id} item={item} queryId={lastQuery?.id} />
            ))}
          </div>
        </Accordion>
      )}

      <div className="actions-stack">
        <button className="primary-button" type="button" onClick={resetFlow}>
          Загрузить другое фото
        </button>
      </div>
    </AppShell>
  );

  const renderRateLimit = () => {
    const now = new Date();
    const resetTime = new Date();
    resetTime.setUTCHours(24, 0, 0, 0);
    const hoursLeft = Math.ceil((resetTime.getTime() - now.getTime()) / 3600000);
    const minutesLeft = Math.ceil((resetTime.getTime() - now.getTime()) / 60000);
    const timeLabel = hoursLeft < 1 ? `${minutesLeft} мин` : `${hoursLeft} ч`;
    return (
      <AppShell title="Streetwear Finder" subtitle="Лимит исчерпан" onBack={() => setScreen('home')}>
        <section className="error-card">
          <div className="error-icon">⏱</div>
          <h2>Дневной лимит исчерпан</h2>
          <p>
            Ты отправил максимальное количество запросов на сегодня. Лимит обновится через{' '}
            <strong>{timeLabel}</strong>.
          </p>
          <div className="tips-card tight" style={{ marginTop: 16 }}>
            <div>
              <p className="eyebrow">Пока ждёшь</p>
              <h3>Посмотри историю поисков</h3>
            </div>
            <ul>
              <li>Все прошлые результаты сохранены в истории.</li>
              <li>Завтра лимит сбросится и можно будет снова искать.</li>
            </ul>
          </div>
          <div className="actions-stack" style={{ marginTop: 20 }}>
            <button className="primary-button" type="button" onClick={openHistory}>
              Открыть историю
            </button>
            <button className="secondary-button" type="button" onClick={() => setScreen('home')}>
              На главный экран
            </button>
          </div>
        </section>
      </AppShell>
    );
  };

  const renderHistory = () => (
    <AppShell title="Streetwear Finder" subtitle="История поисков" onBack={() => setScreen('home')}>
      {historyLoading ? (
        <section className="error-card">
          <p style={{ textAlign: 'center', color: 'var(--text-secondary)', margin: 0 }}>
            Загружаем историю...
          </p>
        </section>
      ) : history.length === 0 ? (
        <section className="error-card">
          <div className="error-icon">○</div>
          <h2>История пуста</h2>
          <p>Загрузи первое фото — результат сохранится здесь.</p>
          <div className="actions-stack" style={{ marginTop: 20 }}>
            <button className="primary-button" type="button" onClick={() => setScreen('home')}>
              Загрузить фото
            </button>
            <button className="secondary-button" type="button" onClick={() => setScreen('home')}>
              ← На главный экран
            </button>
          </div>
        </section>
      ) : (
        <section className="history-list">
          {history.map((item) => {
            const r = item.result as import('./types').ApiVisionResult | null;
            const brand = r?.brand && r.brand !== 'unknown' ? r.brand : 'Бренд не определён';
            const category = r?.category || '';
            const confidence = r?.confidence_score ?? 0;
            const date = new Date(item.created_at).toLocaleDateString('ru-RU', {
              day: 'numeric', month: 'short',
            });
            const imgSrc = item.image_url
              && !item.image_url.startsWith('local://')
              && !item.image_url.includes('minio:')
              ? item.image_url : '';

            const openResult = () => {
              const mapped = mapApiQueryToResult(item);
              setResult(mapped);
              setImageUrl(imgSrc);
              setFromHistory(true);
              setScreen(confidence < 50 ? 'low-confidence' : 'result');
            };

            return (
              <article key={item.id} className="history-card" onClick={openResult}>
                <div className="history-image-shell">
                  {imgSrc
                    ? <img src={imgSrc} alt={brand} className="history-image" onError={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }} />
                    : <div className="history-image-placeholder">SF</div>}
                </div>
                <div className="history-copy">
                  <div className="history-meta">
                    <span className="eyebrow">{date}</span>
                    <span className={`confidence-badge ${confidence < 50 ? 'low' : ''}`}>
                      {confidence}%
                    </span>
                  </div>
                  <h3>{brand}</h3>
                  {category && <p>{category}</p>}
                </div>
                <button
                  className="history-delete"
                  type="button"
                  aria-label="Удалить"
                  onClick={async (e) => {
                    e.stopPropagation();
                    await deleteHistoryItem(item.id).catch(() => null);
                    setHistory((prev) => prev.filter((q) => q.id !== item.id));
                  }}
                >
                  ✕
                </button>
              </article>
            );
          })}
        </section>
      )}
    </AppShell>
  );

  const renderBuy = () => (
    <AppShell title="Streetwear Finder" subtitle="Распознавания" onBack={() => setScreen('home')}>
      <section className="error-card">
        <div className="error-icon">⭐</div>
        <h2>Докупить распознавания</h2>
        <p>
          {freeRemaining > 0
            ? `Сегодня осталось ${freeRemaining} бесплатных. Можно докупить про запас — кредиты не сгорают.`
            : 'Бесплатные на сегодня кончились. Докупи за Telegram Stars — кредиты не сгорают, а за «бренд не определён» мы не списываем.'}
        </p>
        {credits > 0 && (
          <p style={{ color: 'var(--accent)', fontWeight: 700, marginTop: 8 }}>
            На балансе: {credits} распознаваний
          </p>
        )}
      </section>

      <section className="packs-list">
        {packs.map((p) => {
          const perUnit = Math.round((p.stars / p.credits) * 10) / 10;
          return (
            <button key={p.id} className="pack-card" type="button" onClick={() => buyPack(p)}>
              <div className="pack-info">
                <h3>{p.title}</h3>
                <p>≈ {perUnit} ⭐ за распознавание</p>
              </div>
              <span className="pack-price">{p.stars} ⭐</span>
            </button>
          );
        })}
      </section>

      <p className="upload-hint" style={{ textAlign: 'center' }}>
        Оплата звёздами Telegram — без карт, в один тап.
      </p>
    </AppShell>
  );

  const renderError = () => (
    <AppShell title="Streetwear Finder" subtitle="Ошибка обработки" onBack={() => setScreen('home')}>
      <section className="error-card">
        <div className="error-icon">!</div>
        <h2>Не получилось обработать фото</h2>
        <p>{errorMsg || 'Попробуй ещё раз через пару секунд или выбери другое изображение.'}</p>
        <div className="actions-stack">
          <button className="primary-button" type="button" onClick={() => setScreen('preview')}>
            Повторить
          </button>
          <button className="secondary-button" type="button" onClick={resetFlow}>
            На главный экран
          </button>
        </div>
      </section>
    </AppShell>
  );

  if (authLoading) return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', height: '100vh', gap: 16, background: '#0f1117', color: '#c6ff2c' }}>
      <svg width="40" height="52" viewBox="0 0 13 17" fill="none"><path d="M6.5 0L2 8.5H5.5L4 17 11 8.5H7.5L10 0H6.5Z" fill="#c6ff2c"/></svg>
      <span style={{ color: '#aaa', fontSize: 14 }}>Загрузка...</span>
    </div>
  );

  if (authError) return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', height: '100vh', gap: 16, background: '#0f1117', color: '#fff', padding: '0 24px', textAlign: 'center' }}>
      <svg width="40" height="52" viewBox="0 0 13 17" fill="none"><path d="M6.5 0L2 8.5H5.5L4 17 11 8.5H7.5L10 0H6.5Z" fill="#c6ff2c"/></svg>
      <p style={{ margin: 0, fontSize: 16, fontWeight: 600 }}>Не удалось подключиться</p>
      <p style={{ margin: 0, fontSize: 13, color: '#888' }}>Проверь интернет и попробуй снова</p>
      <button onClick={() => window.location.reload()} style={{ marginTop: 8, padding: '12px 28px', background: '#c6ff2c', color: '#0f1117', border: 'none', borderRadius: 12, fontWeight: 700, fontSize: 15, cursor: 'pointer' }}>
        Повторить
      </button>
    </div>
  );

  return (
    <>
      <input ref={galleryInputRef} hidden type="file" accept="image/*" onChange={pickImage} />
      <input ref={cameraInputRef} hidden type="file" accept="image/*" capture="environment" onChange={pickImage} />
      {toastMsg && <div className="toast">{toastMsg}</div>}

      <div className="device-shell">
        {screen === 'splash' && renderSplash()}
        {screen === 'onboarding' && renderOnboarding()}
        {screen === 'home' && renderHome()}
        {screen === 'crop' && (
          <CropScreen
            imageUrl={imageUrl}
            onDone={handleCropDone}
            onSkip={handleCropSkip}
            onBack={() => setScreen('home')}
          />
        )}
        {screen === 'preview' && renderPreview()}
        {screen === 'analyze' && renderAnalyze()}
        {screen === 'result' && renderResult()}
        {screen === 'low-confidence' && renderLowConfidence()}
        {screen === 'rate-limit' && renderRateLimit()}
        {screen === 'history' && renderHistory()}
        {screen === 'discovery' && renderDiscovery()}
        {screen === 'buy' && renderBuy()}
        {screen === 'error' && renderError()}
      </div>
    </>
  );
}
