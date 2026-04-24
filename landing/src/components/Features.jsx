import React from "react";
import "./Features.css";

const items = [
  { title: "Распознавание бренда", desc: "Claude Vision анализирует логотип, крой, принт и фурнитуру. Возвращает бренд с процентом уверенности.", tag: "15–30 сек", accent: true },
  { title: "8+ маркетплейсов",     desc: "Grailed, StockX, GOAT, Farfetch, Lamoda, Depop, Vinted, Poizon — готовые поисковые запросы." },
  { title: "Стилевой поиск",       desc: "Если бренд не определён — AI анализирует силуэт и стиль, подбирает похожие бренды." },
  { title: "История запросов",     desc: "Все результаты сохраняются. Делись находками прямо в Telegram одним нажатием." },
  { title: "Нативный Telegram",    desc: "Работает прямо в мессенджере. Авторизация через Telegram — никаких паролей." },
  { title: "Оценка цены",          desc: "Примерный ценовой диапазон и список маркетплейсов под конкретный бренд и категорию." },
];

export default function Features() {
  return (
    <section id="features" className="features">
      <div className="features__inner">
        <p className="features__eyebrow">Возможности</p>
        <h2 className="features__title">Что умеет Streetwear Finder</h2>
        <div className="features__grid">
          {items.map((f) => (
            <div key={f.title} className={`feat-card${f.accent ? " feat-card--accent" : ""}`}>
              <h3>{f.title}</h3>
              <p>{f.desc}</p>
              {f.tag && <div className="feat-card__tag">{f.tag}</div>}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
