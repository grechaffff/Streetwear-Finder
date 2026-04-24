const DAILY_LIMIT = 15;

interface UploadCardProps {
  onGalleryPick: () => void;
  onCameraPick: () => void;
  queriesUsed: number;
}

export function UploadCard({ onGalleryPick, onCameraPick, queriesUsed }: UploadCardProps) {
  const remaining = Math.max(0, DAILY_LIMIT - queriesUsed);
  const pct = Math.min(100, (queriesUsed / DAILY_LIMIT) * 100);

  return (
    <section className="upload-card">
      <div className="upload-card-header">
        <h2>Найди бренд по фото</h2>
        <p>
          Загрузи снимок вещи — покажем вероятный бренд, похожие модели и ссылки на покупку.
        </p>
      </div>
      <div className="limit-bar-shell">
        <div className="limit-bar-track">
          <div className="limit-bar-fill" style={{ width: `${pct}%` }} />
        </div>
        <span className="limit-bar-label">
          {remaining > 0 ? `${remaining} из ${DAILY_LIMIT} запросов сегодня` : 'Лимит исчерпан на сегодня'}
        </span>
      </div>
      <div className="upload-dashed-zone">
        <div className="upload-icon">⌁</div>
        <p className="upload-title">Поддерживаются фото из галереи и камеры</p>
        <p className="upload-hint">Лучше работает, если видны логотип, принт, ярлык или фурнитура.</p>
      </div>
      <div className="actions-stack">
        <button className="primary-button" type="button" onClick={onCameraPick} disabled={remaining === 0}>
          Сделать фото
        </button>
        <button className="secondary-button" type="button" onClick={onGalleryPick} disabled={remaining === 0}>
          Выбрать из галереи
        </button>
      </div>
    </section>
  );
}
