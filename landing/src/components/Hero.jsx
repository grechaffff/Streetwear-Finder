import React from "react";
import "./Hero.css";

const TG_URL = "https://t.me/streetwearfinder_bot/app";

const TgIcon = () => (
  <svg width="17" height="17" viewBox="0 0 20 20" fill="none">
    <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#05070a"/>
  </svg>
);

const results = [
  { brand: "NIKE",          cat: "Кепка",   pct: 97, delay: "0s",    pos: "hv-card--tl" },
  { brand: "SUPREME",       cat: "Худи",    pct: 94, delay: "1.4s",  pos: "hv-card--tr" },
  { brand: "ADIDAS",        cat: "Куртка",  pct: 91, delay: "2.7s",  pos: "hv-card--bl" },
  { brand: "THE NORTH FACE",cat: "Обувь",   pct: 96, delay: "0.8s",  pos: "hv-card--br" },
];

function BrandCard({ brand, cat, pct, delay, pos }) {
  return (
    <div className={`hv-card ${pos}`} style={{ animationDelay: delay }}>
      <div className="hv-card__top">
        <span className="hv-card__brand">{brand}</span>
        <span className="hv-card__pct">{pct}%</span>
      </div>
      <span className="hv-card__cat">{cat}</span>
      <div className="hv-card__bar">
        <div className="hv-card__fill" style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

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
            <div className="nav__logo-mark">
              <svg width="13" height="17" viewBox="0 0 13 17" fill="none">
                <path d="M6.5 0L2 8.5H5.5L4 17 11 8.5H7.5L10 0H6.5Z" fill="#c6ff2c"/>
              </svg>
            </div>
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

        {/* LEFT */}
        <div className="hero__left">
          <div className="hero__badge">
            <span className="hero__badge-dot" />
            POWERED BY AI
          </div>

          <h1 className="hero__h1">
            Узнай бренд<br />
            одежды<br />
            <em className="hero__accent">по фото</em>
          </h1>

          <p className="hero__sub">
            Загрузи снимок — AI определит бренд, категорию
            и&nbsp;покажет, где купить за&nbsp;15&nbsp;секунд.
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

        {/* RIGHT */}
        <div className="hero__right">
          <div className="hero__visual">
            {results.map((r) => (
              <BrandCard key={r.brand} {...r} />
            ))}
            <div className="hv-phone-glow" />
            <img src="/phone-app.png" alt="Streetwear Finder app" className="hv-phone" />
          </div>
        </div>

      </div>
    </section>
  );
}
