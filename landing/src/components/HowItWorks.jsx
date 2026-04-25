import React from "react";
import "./HowItWorks.css";

const TG_URL = "https://t.me/streetwearfinder_bot/app";

const steps = [
  {
    n: "01",
    title: "Загрузи фото",
    desc: "Сфоткай вещь или выбери из галереи. Лучше работает, если виден логотип, принт, ярлык или фурнитура.",
    icon: (
      <svg width="26" height="26" viewBox="0 0 26 26" fill="none">
        <rect x="3" y="5" width="20" height="16" rx="4" stroke="#c6ff2c" strokeWidth="1.5"/>
        <circle cx="13" cy="13" r="4" stroke="#c6ff2c" strokeWidth="1.5"/>
        <circle cx="19" cy="8" r="2" fill="#c6ff2c"/>
      </svg>
    ),
  },
  {
    n: "02",
    title: "AI анализирует",
    desc: "Claude Vision анализирует логотип, крой, принт и фурнитуру. Возвращает бренд с процентом уверенности за 15–30 сек.",
    icon: (
      <svg width="26" height="26" viewBox="0 0 26 26" fill="none">
        <circle cx="13" cy="13" r="9" stroke="#c6ff2c" strokeWidth="1.5" strokeDasharray="3 2"/>
        <circle cx="13" cy="13" r="4" stroke="#c6ff2c" strokeWidth="1.5"/>
        <path d="M13 4V7M13 19v3M4 13H7M19 13h3" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round"/>
      </svg>
    ),
  },
  {
    n: "03",
    title: "Получи ссылки",
    desc: "Grailed, StockX, GOAT, Poizon, Farfetch и другие — готовые поисковые запросы по нужному бренду одним нажатием.",
    icon: (
      <svg width="26" height="26" viewBox="0 0 26 26" fill="none">
        <rect x="4" y="7" width="18" height="14" rx="3" stroke="#c6ff2c" strokeWidth="1.5"/>
        <path d="M9 5V9M17 5V9" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round"/>
        <path d="M8 16l4 3 7-7" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
      </svg>
    ),
  },
];

export default function HowItWorks() {
  return (
    <section id="how" className="how">
      <div className="inner">
        <div className="how__head">
          <p className="eyebrow">Как это работает</p>
          <h2 className="section-h2 how__h2">Три шага<br />до покупки</h2>
          <p className="how__sub">Никакой регистрации. Прямо в Telegram.</p>
        </div>

        <div className="how__grid">
          {steps.map((s) => (
            <div key={s.n} className="how__card">
              <div className="how__card-top">
                <div className="how__icon">{s.icon}</div>
                <span className="how__n">{s.n}</span>
              </div>
              <h3 className="how__title">{s.title}</h3>
              <p className="how__desc">{s.desc}</p>
            </div>
          ))}
        </div>

        <div className="how__bottom">
          <a href={TG_URL} className="btn-green" target="_blank" rel="noreferrer">
            <svg width="17" height="17" viewBox="0 0 20 20" fill="none">
              <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#05070a"/>
            </svg>
            Попробовать бесплатно
          </a>
        </div>
      </div>
    </section>
  );
}
