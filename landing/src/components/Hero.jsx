import React from "react";
import "./Hero.css";

const TG_URL = "https://t.me/streetwearfinder_bot/app";

/* ── SVG assets ── */
const LogoIcon = () => (
  <svg width="44" height="44" viewBox="0 0 44 44" fill="none">
    <rect width="44" height="44" rx="12" fill="#0b0f15" stroke="#c6ff2c" strokeWidth="2"/>
    <path d="M22 8L14 22h7l-1.5 14L28 22h-7L22 8Z" fill="#c6ff2c"/>
  </svg>
);

const TgIcon = () => (
  <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
    <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#0b0f15"/>
  </svg>
);

const floatCards = [
  {
    cls: "fc--tl",
    img: "https://images.unsplash.com/photo-1556821840-3a63f15732d2?w=120&h=120&fit=crop&crop=center",
    brand: "Stüssy", cat: "Hoodie", conf: 96,
  },
  {
    cls: "fc--tr",
    img: "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=120&h=120&fit=crop&crop=center",
    brand: "Nike", cat: "Sneakers", conf: 91,
  },
  {
    cls: "fc--bl",
    img: "https://images.unsplash.com/photo-1551537482-f2075a1d41f2?w=120&h=120&fit=crop&crop=center",
    brand: "Carhartt WIP", cat: "Jacket", conf: 83,
  },
  {
    cls: "fc--br",
    img: "https://images.unsplash.com/photo-1588850561407-ed78c282e89b?w=120&h=120&fit=crop&crop=center",
    brand: "Supreme", cat: "Cap", conf: 88,
  },
];

export default function Hero() {
  return (
    <section className="hero">
      <div className="hero__glow hero__glow--left" />
      <div className="hero__glow hero__glow--right" />

      {/* ── NAV ── */}
      <header className="hero__header">
        <a href="/" className="hero__logo">
          <LogoIcon />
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

        <a className="hero__tg-btn hero__tg-btn--nav" href={TG_URL} target="_blank" rel="noreferrer">
          <TgIcon /> Открыть в Telegram
        </a>
      </header>

      {/* ── CONTENT ── */}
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
            <span>и где купить</span>
          </h1>

          <p className="hero__subtitle">
            Telegram Mini App, который распознаёт бренды стритвир одежды
            и показывает, где их купить.
          </p>

          <div className="hero__actions">
            <a className="hero__tg-btn" href={TG_URL} target="_blank" rel="noreferrer">
              <TgIcon /> Открыть в Telegram
            </a>
            <a className="hero__secondary-btn" href="#how">Как это работает</a>
          </div>

          <div className="hero__perks">
            <div className="hero__perk">
              <div className="hero__perk-ico">
                <svg width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="2" y="2" width="12" height="12" rx="3" stroke="#c6ff2c" strokeWidth="1.4"/><circle cx="8" cy="8" r="2.5" stroke="#c6ff2c" strokeWidth="1.4"/></svg>
              </div>
              <div>
                <strong>Работает в Telegram Mini App</strong>
                <p>Загрузи фото прямо в чате — никаких отдельных приложений</p>
              </div>
            </div>
            <div className="hero__perk">
              <div className="hero__perk-ico">
                <svg width="16" height="16" viewBox="0 0 16 16" fill="none"><path d="M3 8l4 4 6-6" stroke="#c6ff2c" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round"/></svg>
              </div>
              <div>
                <strong>Без регистрации</strong>
                <p>Авторизация через аккаунт Telegram — одно нажатие</p>
              </div>
            </div>
            <div className="hero__perk">
              <div className="hero__perk-ico">
                <svg width="16" height="16" viewBox="0 0 16 16" fill="none"><rect x="2" y="2" width="5" height="5" rx="1" stroke="#c6ff2c" strokeWidth="1.4"/><rect x="9" y="2" width="5" height="5" rx="1" stroke="#c6ff2c" strokeWidth="1.4"/><rect x="2" y="9" width="5" height="5" rx="1" stroke="#c6ff2c" strokeWidth="1.4"/><rect x="10" y="10" width="2" height="2" fill="#c6ff2c"/><rect x="13" y="10" width="2" height="2" fill="#c6ff2c"/><rect x="10" y="13" width="5" height="2" fill="#c6ff2c"/></svg>
              </div>
              <div>
                <strong>Результат за 15–30 сек</strong>
                <p>Поделись находкой прямо в Telegram</p>
              </div>
            </div>
          </div>
        </div>

        {/* RIGHT — phone + cards */}
        <div className="hero__right">

          {/* floating product cards */}
          {floatCards.map(({ cls, img, brand, cat, conf }) => (
            <div key={brand} className={`fc ${cls}`}>
              <img className="fc__img" src={img} alt={brand} loading="lazy" />
              <div className="fc__body">
                <div className="fc__brand">{brand}</div>
                <div className="fc__cat">{cat}</div>
                <div className="fc__bar-row">
                  <div className="fc__bar"><div className="fc__fill" style={{ width: `${conf}%` }} /></div>
                  <span>{conf}%</span>
                </div>
              </div>
            </div>
          ))}

          {/* phone */}
          <div className="phone">
            <div className="phone__shell">
              <div className="phone__btn phone__btn--vol1" />
              <div className="phone__btn phone__btn--vol2" />
              <div className="phone__btn phone__btn--pwr" />
              <div className="phone__screen">
                <div className="phone__notch" />
                <div className="papp">
                  <div className="papp__bar">
                    <svg width="18" height="18" viewBox="0 0 44 44" fill="none"><rect width="44" height="44" rx="12" fill="#0b0f15" stroke="#c6ff2c" strokeWidth="2"/><path d="M22 8L14 22h7l-1.5 14L28 22h-7L22 8Z" fill="#c6ff2c"/></svg>
                    <span>STREETWEAR FINDER</span>
                  </div>

                  <div className="papp__upload-zone">
                    <svg width="28" height="28" viewBox="0 0 28 28" fill="none"><path d="M14 5v14M7 12l7-7 7 7" stroke="#c6ff2c" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/><path d="M4 22h20" stroke="#c6ff2c" strokeWidth="2" strokeLinecap="round"/></svg>
                    <p>Загрузи фото одежды</p>
                  </div>

                  <div className="papp__result">
                    <div className="papp__result-hdr">
                      <div className="papp__badge">STÜ</div>
                      <div>
                        <div className="papp__brand">Stüssy</div>
                        <div className="papp__sub">Hoodie · $150–300</div>
                      </div>
                      <div className="papp__conf">96%</div>
                    </div>
                    <div className="papp__stores">
                      <span>Grailed</span><span>StockX</span><span>GOAT</span>
                    </div>
                  </div>

                  <button className="papp__cta">Найти похожие →</button>
                </div>
              </div>
            </div>
            <div className="phone__glow" />
          </div>

        </div>
      </div>
    </section>
  );
}
