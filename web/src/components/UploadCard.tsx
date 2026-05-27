interface UploadCardProps {
  onGalleryPick: () => void;
  onCameraPick: () => void;
  queriesUsed: number;
  dailyLimit: number; // 0 = безлимит, счётчик и блокировку не показываем
}

export function UploadCard({
  onGalleryPick,
  onCameraPick,
  queriesUsed,
  dailyLimit,
}: UploadCardProps) {
  const showLimit = dailyLimit > 0;
  const remaining = showLimit ? Math.max(0, dailyLimit - queriesUsed) : 0;
  const pct = showLimit ? Math.min(100, (queriesUsed / dailyLimit) * 100) : 0;
  const exhausted = showLimit && remaining === 0;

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
            {remaining > 0
              ? `${remaining} из ${dailyLimit} запросов сегодня`
              : 'Лимит исчерпан на сегодня'}
          </span>
        </div>
      )}

      <div className="upload-dashed-zone">
        <div className="upload-icon">⌁</div>
        <p className="upload-title">Поддерживаются фото из галереи и камеры</p>
        <p className="upload-hint">Лучше работает, если видны логотип, принт, ярлык или фурнитура.</p>
      </div>
      <div className="actions-stack">
        <button
          className="primary-button"
          type="button"
          onClick={onCameraPick}
          disabled={exhausted}
        >
          Сделать фото
        </button>
        <button
          className="secondary-button"
          type="button"
          onClick={onGalleryPick}
          disabled={exhausted}
        >
          Выбрать из галереи
        </button>
      </div>
    </section>
  );
}
