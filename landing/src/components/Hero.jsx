import React from "react";
import "./Hero.css";

const TG_URL = "https://t.me/streetwearfinder_bot";

const TgIcon = () => (
  <svg width="17" height="17" viewBox="0 0 20 20" fill="none">
    <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#05070a"/>
  </svg>
);

export default function Hero() {
  return (
    <section className="hero">
      <div className="hero__orb hero__orb--a" />
      <div className="hero__orb hero__orb--b" />
      <div className="hero__grain" />

      {/* ── NAV ── */}
      <header className="nav">
        <div className="inner nav__row">
          <a href="/" className="nav__logo">
            <img src="/logo.png" alt="Streetwear Finder" className="nav__logo-img" />
            <div className="nav__logo-text">
              <span>STREETWEAR</span>
              <span>FINDER</span>
            </div>
          </a>
          <nav className="nav__links">
            <a href="#how">Как работает</a>
            <a href="#features">Возможности</a>
            <a href="#faq">FAQ</a>
          </nav>
          <a href={TG_URL} className="nav__cta" target="_blank" rel="noreferrer">
            <TgIcon /> Открыть в Telegram
          </a>
        </div>
      </header>

      {/* ── CONTENT ── */}
      <div className="inner hero__content">

        {/* LEFT TEXT */}
        <div className="hero__left">
          <div className="hero__badge">
            <span className="hero__badge-dot" />
            STREETWEAR FINDER
          </div>

          <h1 className="hero__h1">
            Сфоткай вещь —<br />
            узнай бренд<br />
            <em className="hero__accent">и где купить</em>
          </h1>

          <p className="hero__sub">
            Загрузи фото одежды и получи бренд,
            похожие модели и ссылки на покупку
            на&nbsp;8+ маркетплейсах за&nbsp;15&nbsp;секунд.
          </p>

          <div className="hero__btns">
            <a href={TG_URL} className="btn-green hero__btn-main" target="_blank" rel="noreferrer">
              <TgIcon /> Открыть бесплатно
            </a>
            <a href="#how" className="btn-ghost hero__btn-sec">Как это работает</a>
          </div>

          <div className="hero__stats">
            <div className="hero__stat">
              <span className="hero__stat-val">500+</span>
              <span className="hero__stat-lbl">брендов</span>
            </div>
            <div className="hero__stat-sep" />
            <div className="hero__stat">
              <span className="hero__stat-val">8+</span>
              <span className="hero__stat-lbl">маркетплейсов</span>
            </div>
            <div className="hero__stat-sep" />
            <div className="hero__stat">
              <span className="hero__stat-val">15 сек</span>
              <span className="hero__stat-lbl">на результат</span>
            </div>
          </div>
        </div>

        {/* RIGHT VISUAL */}
        <div className="hero__right">
          {/* Левая колонка карточек */}
          <div className="hv-col hv-col--left">
            <div className="hv-wrap" style={{ animationDelay: "0s", transform: "rotate(-7deg)" }}>
              <img src="/hoodie-tnf.png" alt="The North Face hoodie" className="hv-wrap__img" />
            </div>
            <div className="hv-wrap" style={{ animationDelay: "2.2s", transform: "rotate(5deg)" }}>
              <img src="/jacket-adidas.png" alt="Adidas jacket" className="hv-wrap__img" />
            </div>
          </div>

          {/* Телефон по центру */}
          <div className="hv-phone-wrap">
            <div className="hv-phone-glow" />
            <img src="/phone-app.png" alt="Streetwear Finder app" className="hv-phone" />
          </div>

          {/* Правая колонка карточек */}
          <div className="hv-col hv-col--right">
            <div className="hv-wrap" style={{ animationDelay: "1.1s", transform: "rotate(7deg)" }}>
              <img src="/cap-nike.png" alt="Nike cap" className="hv-wrap__img" />
            </div>
            <div className="hv-wrap" style={{ animationDelay: "1.8s", transform: "rotate(-6deg)" }}>
              <img src="/shoe-nike.png" alt="Nike Dunk Low" className="hv-wrap__img" />
            </div>
          </div>
        </div>

      </div>
    </section>
  );
}
