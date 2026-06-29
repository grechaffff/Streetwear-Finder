interface UploadCardProps {
  onGalleryPick: () => void;
  onCameraPick: () => void;
  freeRemaining: number;
  freeLimit: number; // 0 = безлимит, счётчик и блокировку не показываем
  credits: number;
  onBuy: () => void;
}

export function UploadCard({
  onGalleryPick,
  onCameraPick,
  freeRemaining,
  freeLimit,
  credits,
  onBuy,
}: UploadCardProps) {
  const showLimit = freeLimit > 0;
  const used = showLimit ? Math.max(0, freeLimit - freeRemaining) : 0;
  const pct = showLimit ? Math.min(100, (used / freeLimit) * 100) : 0;
  // Полностью исчерпано только когда нет ни бесплатных на сегодня, ни кредитов.
  const exhausted = showLimit && freeRemaining === 0 && credits === 0;

  return (
    <section className="upload-card">
      <div className="upload-card-header">
        <h2>Найди бренд по фото</h2>
        <p>
          Загрузи снимок вещи — покажем вероятный бренд, похожие модели и ссылки на покупку.
        </p>
      </div>

      {showLimit && (
        <div className="limit-bar-shell">
          <div className="limit-bar-track">
            <div className="limit-bar-fill" style={{ width: `${pct}%` }} />
          </div>
          <span className="limit-bar-label">
            {freeRemaining > 0
              ? `${freeRemaining} из ${freeLimit} бесплатных сегодня`
              : credits > 0
                ? 'Бесплатные на сегодня кончились'
                : 'Лимит исчерпан на сегодня'}
            {credits > 0 && ` · ${credits} ⭐ распознаваний`}
          </span>
        </div>
      )}

      <div className="upload-dashed-zone">
        <div className="upload-icon">⌁</div>
        <p className="upload-title">Поддерживаются фото из галереи и камеры</p>
        <p className="upload-hint">Лучше работает, если видны логотип, принт, ярлык или фурнитура.</p>
      </div>

      {exhausted ? (
        <div className="actions-stack">
          <button className="primary-button" type="button" onClick={onBuy}>
            Докупить распознавания ⭐
          </button>
          <p className="upload-hint" style={{ textAlign: 'center', margin: 0 }}>
            Бесплатные обновятся завтра
          </p>
        </div>
      ) : (
        <div className="actions-stack">
          <button className="primary-button" type="button" onClick={onCameraPick}>
            Сделать фото
          </button>
          <button className="secondary-button" type="button" onClick={onGalleryPick}>
            Выбрать из галереи
          </button>
        </div>
      )}
    </section>
  );
}
