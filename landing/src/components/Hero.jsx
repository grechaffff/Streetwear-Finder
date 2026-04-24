import React from "react";
import "./Hero.css";

const TG_URL = "https://t.me/streetwearfinder_bot/app";

export default function Hero() {
  return (
    <section className="hero">
      <div className="hero__glow hero__glow--left" />
      <div className="hero__glow hero__glow--right" />

      {/* NAV */}
      <header className="hero__header">
        <div className="hero__logo">
          <div className="hero__logo-box">SF</div>
          <div className="hero__logo-text">
            <span>STREETWEAR</span>
            <span>FINDER</span>
          </div>
        </div>

        <nav className="hero__nav">
          <a href="#how">Как это работает</a>
          <a href="#features">Возможности</a>
          <a href="#faq">FAQ</a>
        </nav>

        <a className="hero__tg-btn hero__tg-btn--desktop" href={TG_URL} target="_blank" rel="noreferrer">
          Открыть в Telegram
        </a>
      </header>

      {/* CONTENT */}
      <div className="hero__content">

        {/* LEFT */}
        <div className="hero__left">
          <div className="hero__badge">Работает в Telegram Mini App</div>

          <h1 className="hero__title">
            Загрузи фото —<br />
            узнай бренд<br />
            <span>и где купить</span>
          </h1>

          <p className="hero__subtitle">
            Telegram Mini App, который распознаёт бренды стритвир одежды
            и показывает, где их купить.
          </p>

          <div className="hero__actions">
            <a className="hero__tg-btn" href={TG_URL} target="_blank" rel="noreferrer">
              Открыть в Telegram
            </a>
            <a className="hero__secondary-btn" href="#how">
              Как это работает
            </a>
          </div>

          <div className="hero__features">
            <div className="hero__feature">
              <div className="hero__feature-icon">◉</div>
              <div>
                <strong>Бренд и категория</strong>
                <p>Определяем бренд, тип вещи и процент уверенности.</p>
              </div>
            </div>
            <div className="hero__feature">
              <div className="hero__feature-icon">◉</div>
              <div>
                <strong>Где купить</strong>
                <p>Магазины, маркетплейсы и ресейл-площадки.</p>
              </div>
            </div>
            <div className="hero__feature">
              <div className="hero__feature-icon">◉</div>
              <div>
                <strong>Поиск по стилю</strong>
                <p>Если бренд не определён — подбираем по силуэту и деталям.</p>
              </div>
            </div>
          </div>
        </div>

        {/* RIGHT */}
        <div className="hero__right">
          <div className="hero__floating hero__floating--one">Nike</div>
          <div className="hero__floating hero__floating--two">Supreme</div>
          <div className="hero__floating hero__floating--three">Stüssy</div>
          <div className="hero__floating hero__floating--four">Carhartt</div>

          <div className="hero__phone">
            <div className="hero__phone-top">STREETWEAR FINDER</div>
            <h3>Результат поиска</h3>

            <div className="hero__result-card">
              <div className="hero__item-image" />
              <div className="hero__result-info">
                <span className="hero__label">Вероятный бренд</span>
                <strong>Stüssy</strong>
                <p>Худи · streetwear</p>
                <div className="hero__score">Уверенность: 96%</div>
              </div>
            </div>

            <div className="hero__block">
              <div className="hero__block-head">
                <span>Похожие вещи</span>
                <a href={TG_URL}>Смотреть все</a>
              </div>
              <div className="hero__similar-grid">
                <div className="hero__similar-item" />
                <div className="hero__similar-item" />
                <div className="hero__similar-item" />
              </div>
            </div>

            <div className="hero__block">
              <div className="hero__block-head">
                <span>Где купить</span>
              </div>
              <div className="hero__shop-row">
                <span>Grailed</span><span>от $89</span>
              </div>
              <div className="hero__shop-row">
                <span>StockX</span><span>от $129</span>
              </div>
              <div className="hero__shop-row">
                <span>GOAT</span><span>от $118</span>
              </div>
            </div>
          </div>
        </div>

      </div>
    </section>
  );
}
