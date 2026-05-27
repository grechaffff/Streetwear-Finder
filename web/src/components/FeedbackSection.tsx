import { useState } from 'react';
import type { BrandOption } from '../types';
import { hapticLight, hapticSuccess } from '../lib/tg';

type Stage = 'ask' | 'wrong-form';

interface FeedbackSectionProps {
  brand: string;
  similarBrands: BrandOption[];
  brandHypothesis?: string;
  onCorrect: () => void;
  onWrong: (realBrand: string) => void; // realBrand может быть пустым
}

const isKnownBrand = (b: string) =>
  !!b && b !== 'unknown' && b !== 'Неизвестный бренд';

export function FeedbackSection({
  brand,
  similarBrands,
  brandHypothesis,
  onCorrect,
  onWrong,
}: FeedbackSectionProps) {
  const [stage, setStage] = useState<Stage>('ask');
  const [realBrand, setRealBrand] = useState('');

  const handleCorrect = () => {
    hapticSuccess();
    onCorrect();
  };

  const handleWrong = () => {
    hapticLight();
    setStage('wrong-form');
  };

  const handleSubmitBrand = (brandName: string) => {
    hapticLight();
    onWrong(brandName.trim());
  };

  const candidates = Array.from(
    new Set(
      [brandHypothesis, ...similarBrands.map((b) => b.name)]
        .filter(Boolean)
        .filter((b) => b !== brand) as string[],
    ),
  ).slice(0, 6);

  if (stage === 'wrong-form') {
    return (
      <section className="feedback-pill feedback-pill--expanded">
        <div className="feedback-heading">
          <p className="eyebrow">А что это на самом деле?</p>
          <h3>Подскажи бренд</h3>
        </div>

        {candidates.length > 0 && (
          <div className="feedback-brand-chips">
            {candidates.map((name) => (
              <button
                key={name}
                type="button"
                className="brand-chip"
                onClick={() => handleSubmitBrand(name)}
              >
                {name}
              </button>
            ))}
          </div>
        )}

        <div className="feedback-brand-input">
          <input
            type="text"
            value={realBrand}
            onChange={(e) => setRealBrand(e.target.value)}
            placeholder="Например: Amiri"
            maxLength={64}
          />
          <button
            type="button"
            className="primary-button compact"
            disabled={realBrand.trim().length < 2}
            onClick={() => handleSubmitBrand(realBrand)}
          >
            Подтвердить
          </button>
        </div>

        <button
          type="button"
          className="feedback-skip"
          onClick={() => handleSubmitBrand('')}
        >
          Не знаю — просто отметить «неверно»
        </button>
      </section>
    );
  }

  // stage === 'ask' — компактная pill между ResultHero и блоками магазинов
  return (
    <section className="feedback-pill" role="group" aria-label="Оценка распознавания">
      <span className="feedback-pill__title">
        {isKnownBrand(brand) ? '🤔 Распознали правильно?' : '🤔 Знаешь что это?'}
      </span>
      <div className="feedback-pill__actions">
        <button type="button" className="feedback-pill-btn correct" onClick={handleCorrect}>
          ✓ Да
        </button>
        <button type="button" className="feedback-pill-btn wrong" onClick={handleWrong}>
          ✗ Нет
        </button>
      </div>
    </section>
  );
}
