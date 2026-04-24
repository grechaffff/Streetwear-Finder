import React from "react";
import "./Hero.css";

const TG_URL = "https://t.me/streetwearfinder_bot/app";

const TgIcon = () => (
  <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
    <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#0b0f15"/>
  </svg>
);

const cards = [
  { img: "/HoodieTNF.png",      brand: "The North Face", cat: "Hoodie",       conf: 94, cls: "card--tl" },
  { img: "/nikeBeasbole.png",   brand: "Nike",           cat: "Baseball Cap", conf: 91, cls: "card--tr" },
  { img: "/nikeDinkLow.png",    brand: "Nike",           cat: "Dunk Low",     conf: 97, cls: "card--bl" },
  { img: "/zip-hoodAdidas.png", brand: "Adidas",         cat: "Track Jacket", conf: 88, cls: "card--br" },
];

export default function Hero() {
  return (
    <section className="hero">
      <div className="hero__glow hero__glow--l" />
      <div className="hero__glow hero__glow--r" />

      {/* NAV */}
      <header className="hero__nav-wrap">
        <div className="hero__nav-inner">
          <a href="/" className="hero__logo">
            <svg width="40" height="40" viewBox="0 0 40 40" fill="none">
              <rect width="40" height="40" rx="10" fill="#0b0f15" stroke="#c6ff2c" strokeWidth="2"/>
              <path d="M20 7L13 20h6l-1.5 13L27 20h-6L20 7Z" fill="#c6ff2c"/>
            </svg>
            <div className="hero__logo-text">
              <span>STREETWEAR</span>
              <span>FINDER</span>
            </div>
          </a>

          <nav className="hero__nav">
            <a href="#how">Как это работает</a>
            <a href="#features">Возможности</a>
            <a href="#faq">FAQ</a>
            <a href="#contacts">Контакты</a>
          </nav>

          <a href={TG_URL} className="btn-green btn-sm" target="_blank" rel="noreferrer">
            Открыть в Telegram
          </a>
        </div>
      </header>

      {/* CONTENT */}
      <div className="hero__content">

        {/* LEFT */}
        <div className="hero__left">
          <div className="hero__badge">
            <svg width="10" height="10" viewBox="0 0 10 10"><circle cx="5" cy="5" r="5" fill="#c6ff2c"/><path d="M5.3 1L3 5.5H5L4.7 9 7 4.5H5L5.3 1Z" fill="#0b0f15"/></svg>
            POWERED BY AI
          </div>

          <h1 className="hero__title">
            Загрузи фото —<br/>
            узнай бренд<br/>
            <span className="hero__accent">и где купить</span>
          </h1>

          <p className="hero__sub">
            Telegram Mini App, который распознаёт бренды стритвир одежды
            и показывает, где их купить.
          </p>

          <div className="hero__btns">
            <a href={TG_URL} className="btn-green btn-lg" target="_blank" rel="noreferrer">
              <TgIcon /> Открыть в Telegram
            </a>
            <a href="#how" className="btn-ghost">Как это работает</a>
          </div>

          <div className="hero__perks">
            <div className="hero__perk">
              <div className="perk-ico">
                <svg width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="2" y="2" width="12" height="12" rx="3" stroke="#c6ff2c" strokeWidth="1.4"/><circle cx="8" cy="8" r="2.5" stroke="#c6ff2c" strokeWidth="1.4"/></svg>
              </div>
              <div>
                <strong>Работает в Telegram Mini App</strong>
                <p>Никаких отдельных приложений — прямо в Telegram</p>
              </div>
            </div>
            <div className="hero__perk">
              <div className="perk-ico">
                <svg width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M3 8l4 4 6-6" stroke="#c6ff2c" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round"/></svg>
              </div>
              <div>
                <strong>Без регистрации</strong>
                <p>Авторизация через Telegram — одно нажатие</p>
              </div>
            </div>
            <div className="hero__perk">
              <div className="perk-ico">
                <svg width="16" height="16" viewBox="0 0 16 16" fill="none"><circle cx="8" cy="8" r="6" stroke="#c6ff2c" strokeWidth="1.4"/><path d="M8 5v3l2 2" stroke="#c6ff2c" strokeWidth="1.4" strokeLinecap="round"/></svg>
              </div>
              <div>
                <strong>Результат за 15–30 сек</strong>
                <p>Поделись находкой прямо в Telegram</p>
              </div>
            </div>
          </div>
        </div>

        {/* RIGHT */}
        <div className="hero__right">

          {/* floating clothing cards */}
          {cards.map(({ img, brand, cat, conf, cls }) => (
            <div key={cls} className={`fcard ${cls}`}>
              <div className="fcard__img-wrap">
                <img src={img} alt={brand} className="fcard__img" />
              </div>
              <div className="fcard__body">
                <div className="fcard__brand">{brand}</div>
                <div className="fcard__cat">{cat}</div>
                <div className="fcard__bar-row">
                  <div className="fcard__bar">
                    <div className="fcard__fill" style={{ width: `${conf}%` }} />
                  </div>
                  <span className="fcard__conf">{conf}%</span>
                </div>
              </div>
            </div>
          ))}

          {/* phone mockup */}
          <div className="hero__phone-wrap">
            <img src="/phone.png" alt="Streetwear Finder App" className="hero__phone-img" />
            <div className="hero__phone-glow" />
          </div>

        </div>
      </div>
    </section>
  );
}
