interface UploadCardProps {
  onGalleryPick: () => void;
  onCameraPick: () => void;
}

export function UploadCard({ onGalleryPick, onCameraPick }: UploadCardProps) {
  return (
    <section className="upload-card">
      <div className="upload-card-header">
        <span className="upload-badge">MVP</span>
        <h2>Найди бренд по фото</h2>
        <p>
          Загрузи снимок вещи — покажем вероятный бренд, похожие модели и ссылки на покупку.
        </p>
      </div>
      <div className="upload-dashed-zone">
        <div className="upload-icon">⌁</div>
        <p className="upload-title">Поддерживаются фото из галереи и камеры</p>
        <p className="upload-hint">Лучше работает, если видны логотип, принт, ярлык или фурнитура.</p>
      </div>
      <div className="actions-stack">
        <button className="primary-button" type="button" onClick={onCameraPick}>
          Сделать фото
        </button>
        <button className="secondary-button" type="button" onClick={onGalleryPick}>
          Выбрать из галереи
        </button>
      </div>
    </section>
  );
}
