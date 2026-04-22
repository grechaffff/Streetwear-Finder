interface ResultHeroProps {
  imageUrl?: string;
  brand: string;
  title: string;
  category: string;
  confidence: number;
  note: string;
}

export function ResultHero({ imageUrl, brand, title, category, confidence, note }: ResultHeroProps) {
  return (
    <section className="result-hero-card">
      <div className="preview-image-shell result-image-shell">
        {imageUrl ? <img src={imageUrl} alt="Загруженная вещь" className="preview-image" /> : <div className="image-placeholder">PHOTO</div>}
      </div>
      <div className="result-copy">
        <div className="eyebrow-row">
          <span className="eyebrow">Результат распознавания</span>
          <span className="confidence-badge">Уверенность {confidence}%</span>
        </div>
        <h2>{brand}</h2>
        <p className="result-title">{title}</p>
        <p className="result-category">{category}</p>
        <p className="result-note">{note}</p>
      </div>
    </section>
  );
}
