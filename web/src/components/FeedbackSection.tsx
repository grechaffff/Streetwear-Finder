import { useState } from 'react';
import type { BrandOption } from '../types';
import { hapticLight, hapticSuccess } from '../lib/tg';

type Stage = 'ask' | 'wrong-form' | 'done';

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
    setStage('done');
    onCorrect();
  };

  const handleWrong = () => {
    hapticLight();
    setStage('wrong-form');
  };

  const handleSubmitBrand = (brandName: string) => {
    hapticLight();
    setStage('done');
    onWrong(brandName.trim());
  };

  // Кандидаты для чипов в форме «какой реальный бренд»:
  //   1) гипотеза модели (если есть) — она часто угадывает почти верно;
  //   2) similar_brands — следующие по близости;
  //   3) дедуп + макс 6 чипов.
  const candidates = Array.from(
    new Set(
      [brandHypothesis, ...similarBrands.map((b) => b.name)]
        .filter(Boolean)
        .filter((b) => b !== brand) as string[],
    ),
  ).slice(0, 6);

  if (stage === 'done') {
    return (
      <section className="feedback-card feedback-done">
        <span className="feedback-check">✓</span>
        <p>Спасибо за оценку — это поможет нам делать распознавание точнее.</p>
      </section>
    );
  }

  if (stage === 'wrong-form') {
    return (
      <section className="feedback-card">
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

  // stage === 'ask'
  return (
    <section className="feedback-card">
      <div className="feedback-heading">
        <p className="eyebrow">Оценка</p>
        <h3>{isKnownBrand(brand) ? 'Распознали правильно?' : 'Ты знаешь что это?'}</h3>
      </div>
      <div className="feedback-actions">
        <button type="button" className="feedback-btn correct" onClick={handleCorrect}>
          ✓ {isKnownBrand(brand) ? 'Да, это оно' : 'Да, это нашёл'}
        </button>
        <button type="button" className="feedback-btn wrong" onClick={handleWrong}>
          ✗ {isKnownBrand(brand) ? 'Не то' : 'Подскажу бренд'}
        </button>
      </div>
    </section>
  );
}
