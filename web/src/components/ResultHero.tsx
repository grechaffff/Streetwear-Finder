import { useState } from 'react';

const NOTE_LIMIT = 120;

interface ResultHeroProps {
  imageUrl?: string;
  brand: string;
  title: string;
  category: string;
  confidence: number;
  note: string;
}

export function ResultHero({
  imageUrl,
  brand,
  title,
  category,
  confidence,
  note,
}: ResultHeroProps) {
  const [expanded, setExpanded] = useState(false);
  const isLong = note.length > NOTE_LIMIT;
  const displayNote = isLong && !expanded ? note.slice(0, NOTE_LIMIT).trimEnd() + '…' : note;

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
