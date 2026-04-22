interface OnboardingProps {
  title: string;
  text: string;
  index: number;
  total: number;
  onNext: () => void;
  onSkip: () => void;
}

export function Onboarding({ title, text, index, total, onNext, onSkip }: OnboardingProps) {
  return (
    <section className="onboarding-card">
      <div className="step-chip">0{index + 1} / 0{total}</div>
      <div className="accent-line" />
      <h2>{title}</h2>
      <p>{text}</p>
      <div className="dots" aria-label="Шаги онбординга">
        {Array.from({ length: total }).map((_, dotIndex) => (
          <span key={dotIndex} className={dotIndex === index ? 'dot active' : 'dot'} />
        ))}
      </div>
      <div className="actions-row">
        <button className="secondary-button" type="button" onClick={onSkip}>
          Пропустить
        </button>
        <button className="primary-button" type="button" onClick={onNext}>
          {index === total - 1 ? 'В приложение' : 'Продолжить'}
        </button>
      </div>
    </section>
  );
}
