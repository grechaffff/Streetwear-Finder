import React, { useState } from "react";
import "./FAQ.css";

const items = [
  { q: "Какие форматы фото поддерживаются?", a: "JPEG, PNG и WebP. Максимальный размер — 5 МБ. Изображение автоматически оптимизируется перед анализом." },
  { q: "Как долго длится анализ?", a: "Обычно 15–30 секунд. В редких случаях до 60 секунд при сложных изображениях или высокой нагрузке." },
  { q: "Что если бренд не определяется?", a: "При уверенности ниже 50% включается стилевой режим: AI анализирует силуэт, крой и детали, подбирает похожие бренды и поисковые запросы для маркетплейсов." },
  { q: "Какие маркетплейсы поддерживаются?", a: "Grailed, StockX, GOAT, Farfetch, Lamoda, Depop, Vinted, Poizon. Список формируется под конкретный бренд автоматически." },
  { q: "Нужно ли устанавливать приложение?", a: "Нет. Streetwear Finder — это Telegram Mini App. Открывается прямо в мессенджере без установки. Найди @streetwearfinder_bot и нажми Запустить." },
  { q: "Мои фото куда-то сохраняются?", a: "Фото загружаются для анализа и сохраняются в истории. Удалить любую запись можно прямо в приложении." },
];

function Item({ q, a }) {
  const [open, setOpen] = useState(false);
  return (
    <div className={`faq-item${open ? " faq-item--open" : ""}`}>
      <button className="faq-item__q" onClick={() => setOpen(!open)}>
        {q}
        <span className="faq-item__icon">{open ? "−" : "+"}</span>
      </button>
      {open && <p className="faq-item__a">{a}</p>}
    </div>
  );
}

export default function FAQ() {
  return (
    <section id="faq" className="faq">
      <div className="faq__inner">
        <div className="faq__left">
          <p className="faq__eyebrow">FAQ</p>
          <h2 className="faq__title">Частые<br />вопросы</h2>
          <p className="faq__hint">
            Не нашёл ответ?<br />
            Пиши{" "}
            <a href="https://t.me/streetwearfinder_bot" target="_blank" rel="noreferrer">
              @streetwearfinder_bot
            </a>
          </p>
        </div>
        <div className="faq__list">
          {items.map((it) => <Item key={it.q} {...it} />)}
        </div>
      </div>
    </section>
  );
}
