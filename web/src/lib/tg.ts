// Утилиты для интеграции с Telegram WebApp SDK.
// Когда mini-app открыт внутри Telegram — используем нативные методы (внутренний
// браузер не выкидывает юзера в Chrome, тактильный отклик и т.п.). В обычном
// браузере (dev / web preview) — корректный fallback.

type TgWebApp = {
  initData?: string;
  ready?: () => void;
  expand?: () => void;
  openLink?: (url: string, opts?: { try_instant_view?: boolean }) => void;
  openTelegramLink?: (url: string) => void;
  HapticFeedback?: {
    impactOccurred?: (style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft') => void;
    notificationOccurred?: (type: 'error' | 'success' | 'warning') => void;
    selectionChanged?: () => void;
  };
};

function tg(): TgWebApp | undefined {
  return (window as unknown as { Telegram?: { WebApp?: TgWebApp } }).Telegram?.WebApp;
}

/** Открыть внешнюю ссылку. Внутри TG — нативно (без выхода из приложения). */
export function openExternal(url: string) {
  const t = tg();
  if (t?.openLink) {
    t.openLink(url, { try_instant_view: false });
  } else {
    window.open(url, '_blank', 'noopener,noreferrer');
  }
}

/** Открыть t.me-ссылку (шеринг, переход в бот и т.п.). */
export function openTelegram(url: string) {
  const t = tg();
  if (t?.openTelegramLink) {
    t.openTelegramLink(url);
  } else {
    window.open(url, '_blank', 'noopener,noreferrer');
  }
}

/** Лёгкий тактильный отклик (например при копировании / клике на карточку). */
export function hapticLight() {
  tg()?.HapticFeedback?.impactOccurred?.('light');
}

/** Средний тактильный отклик (для важных действий — анализ, переход). */
export function hapticMedium() {
  tg()?.HapticFeedback?.impactOccurred?.('medium');
}

/** Уведомление об успехе (например результат распознан с высокой уверенностью). */
export function hapticSuccess() {
  tg()?.HapticFeedback?.notificationOccurred?.('success');
}

/** Шеринг в Telegram через стандартный t.me/share/url. */
export function shareToTelegram(url: string, text: string) {
  const shareUrl = `https://t.me/share/url?url=${encodeURIComponent(url)}&text=${encodeURIComponent(text)}`;
  openTelegram(shareUrl);
}

export const isInTelegram = (): boolean => !!tg()?.initData;
