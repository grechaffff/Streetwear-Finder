import { useState } from 'react';

const NOTE_LIMIT = 120;

interface ResultHeroProps {
  imageUrl?: string;
  brand: string;
  brandHypothesis?: string;
  title: string;
  category: string;
  confidence: number;
  note: string;
}

export function ResultHero({
  imageUrl,
  brand,
  brandHypothesis,
  title,
  category,
  confidence,
  note,
}: ResultHeroProps) {
  const [expanded, setExpanded] = useState(false);
  const isLong = note.length > NOTE_LIMIT;
  const displayNote = isLong && !expanded ? note.slice(0, NOTE_LIMIT).trimEnd() + '…' : note;
  const isUnknown = brand === 'unknown' || brand === 'Неизвестный бренд' || !brand;
  const showHypothesis = isUnknown && !!brandHypothesis;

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
        {showHypothesis && (
          <div className="brand-hypothesis">
            <span className="hypothesis-label">Возможно</span>
            <strong>{brandHypothesis}</strong>
            <span className="hypothesis-hint">— переснимай бирку чтобы подтвердить</span>
          </div>
        )}
        <p className="result-title">{title}</p>
        <p className="result-category">{category}</p>
        {note && (
          <div className="result-note-wrap">
            <p className="result-note">{displayNote}</p>
            {isLong && (
              <button
                type="button"
                className="result-note-toggle"
                onClick={() => setExpanded((v) => !v)}
              >
                {expanded ? 'Свернуть' : 'Читать полностью'}
              </button>
            )}
          </div>
        )}
      </div>
    </section>
  );
}
