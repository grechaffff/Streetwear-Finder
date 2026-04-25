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

function FaqItem({ q, a }) {
  const [open, setOpen] = useState(false);
  return (
    <div className={`faq-i${open ? " faq-i--open" : ""}`}>
      <button className="faq-i__q" onClick={() => setOpen((o) => !o)} aria-expanded={open}>
        <span>{q}</span>
        <div className="faq-i__btn">
          <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
            <path
              d={open ? "M2 6h8" : "M6 2v8M2 6h8"}
              stroke="currentColor"
              strokeWidth="1.6"
              strokeLinecap="round"
            />
          </svg>
        </div>
      </button>
      <div className={`faq-i__body${open ? " faq-i__body--open" : ""}`}>
        <div className="faq-i__body-inner">
          <p className="faq-i__a">{a}</p>
        </div>
      </div>
    </div>
  );
}

export default function FAQ() {
  return (
    <section id="faq" className="faq">
      <div className="inner faq__inner">
        <div className="faq__left">
          <p className="eyebrow">FAQ</p>
          <h2 className="section-h2 faq__h2">Часто<br />задаваемые<br />вопросы</h2>
          <p className="faq__hint">
            Не нашёл ответ?{" "}
            <a href="https://t.me/streetwearfinder_bot" target="_blank" rel="noreferrer">
              Напиши нам →
            </a>
          </p>
        </div>

        <div className="faq__list">
          {items.map((it) => (
            <FaqItem key={it.q} {...it} />
          ))}
        </div>
      </div>
    </section>
  );
}
