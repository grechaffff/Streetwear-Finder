import React from "react";
import "./Features.css";

const feats = [
  {
    key: "brand",
    title: "Распознавание бренда",
    desc: "Загрузи фото — алгоритм распознаёт логотип, принт, крой и фурнитуру. Возвращает бренд с процентом уверенности.",
    tag: "15–30 сек",
    wide: true,
    icon: (
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
        <path d="M12 2.5L3 7v5.5c0 5.25 3.75 10.15 9 11.35C17.25 22.65 21 17.75 21 12.5V7L12 2.5Z" stroke="#c6ff2c" strokeWidth="1.5" strokeLinejoin="round"/>
        <path d="M9 12l2.5 2.5L15.5 10" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
      </svg>
    ),
  },
  {
    key: "markets",
    title: "8+ маркетплейсов",
    desc: "Grailed, StockX, GOAT, Farfetch, Lamoda, Depop, Vinted, Poizon — готовые поисковые запросы.",
    icon: (
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
        <rect x="3" y="7" width="18" height="13" rx="3" stroke="#c6ff2c" strokeWidth="1.5"/>
        <path d="M3 11h18M8 7V5M16 7V5" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round"/>
      </svg>
    ),
  },
  {
    key: "style",
    title: "Стилевой поиск",
    desc: "Если бренд не определён — AI анализирует силуэт и крой, подбирает похожие бренды.",
    icon: (
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
        <circle cx="11" cy="11" r="7" stroke="#c6ff2c" strokeWidth="1.5"/>
        <path d="M16.5 16.5L21 21" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round"/>
        <path d="M8 11h6M11 8v6" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round"/>
      </svg>
    ),
  },
  {
    key: "history",
    title: "История запросов",
    desc: "Все результаты сохраняются. Делись находками прямо в Telegram одним нажатием.",
    icon: (
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
        <circle cx="12" cy="12" r="9" stroke="#c6ff2c" strokeWidth="1.5"/>
        <path d="M12 7v5l3.5 3.5" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"/>
      </svg>
    ),
  },
  {
    key: "auth",
    title: "Без регистрации",
    desc: "Авторизация через Telegram. Никаких паролей — одно нажатие и готово.",
    icon: (
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
        <rect x="5" y="11" width="14" height="10" rx="3" stroke="#c6ff2c" strokeWidth="1.5"/>
        <path d="M8 11V7a4 4 0 1 1 8 0v4" stroke="#c6ff2c" strokeWidth="1.5" strokeLinecap="round"/>
        <circle cx="12" cy="16" r="1.5" fill="#c6ff2c"/>
      </svg>
    ),
  },
  {
    key: "price",
    title: "Оценка цены",
    desc: "Примерный ценовой диапазон и список маркетплейсов под конкретный бренд и категорию.",
    icon: (
      <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
        <path d="M12 2L2 7l10 5 10-5-10-5Z" stroke="#c6ff2c" strokeWidth="1.5" strokeLinejoin="round"/>
        <path d="M2 17l10 5 10-5M2 12l10 5 10-5" stroke="#c6ff2c" strokeWidth="1.5" strokeLinejoin="round"/>
      </svg>
    ),
  },
];

export default function Features() {
  return (
    <section id="features" className="features">
      <div className="inner">
        <div className="features__head">
          <p className="eyebrow">Возможности</p>
          <h2 className="section-h2">Что умеет<br />Streetwear Finder</h2>
        </div>

        <div className="features__grid">
          {feats.map((f) => (
            <div key={f.key} className={`feat${f.wide ? " feat--wide" : ""}`}>
              <div className="feat__icon">{f.icon}</div>
              <h3 className="feat__title">{f.title}</h3>
              <p className="feat__desc">{f.desc}</p>
              {f.tag && <span className="feat__tag">{f.tag}</span>}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
