import React from "react";
import "./HowItWorks.css";

const steps = [
  {
    num: "01",
    title: "Загрузи фото",
    desc: "Сфоткай вещь или загрузи из галереи. Лучше работает, если виден логотип, принт, ярлык или фурнитура. JPEG, PNG, WebP до 5 МБ.",
  },
  {
    num: "02",
    title: "Получи бренд",
    desc: "AI анализирует фото и возвращает бренд, категорию, цвет и оценку уверенности за 15–30 секунд.",
  },
  {
    num: "03",
    title: "Открой, где купить",
    desc: "Grailed, StockX, GOAT, Poizon, Farfetch и другие — готовые поисковые запросы в одно нажатие.",
  },
];

export default function HowItWorks() {
  return (
    <section id="how" className="how">
      <div className="how__inner">
        <p className="how__eyebrow">Как это работает</p>
        <h2 className="how__title">Три шага до покупки</h2>

        <div className="how__steps">
          {steps.map((s, i) => (
            <React.Fragment key={s.num}>
              <div className="how__step">
                <div className="how__step-num">{s.num}</div>
                <h3>{s.title}</h3>
                <p>{s.desc}</p>
              </div>
              {i < steps.length - 1 && (
                <div className="how__arrow">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
                    <path d="M5 12h14M13 6l6 6-6 6" stroke="#2a2a2a" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
                  </svg>
                </div>
              )}
            </React.Fragment>
          ))}
        </div>

        <div className="how__cta">
          <p>Открой прямо сейчас — бесплатно, без регистрации</p>
          <a href="https://t.me/streetwearfinder_bot/app" className="how__btn" target="_blank" rel="noreferrer">
            Открыть @streetwearfinder_bot
          </a>
        </div>
      </div>
    </section>
  );
}
