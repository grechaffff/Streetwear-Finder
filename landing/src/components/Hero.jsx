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

/* clothing SVG silhouettes for product cards */
const HoodieIcon = () => (
  <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
    <path d="M16 8C16 8 12 10 8 16L4 28h8v14h24V28h8L40 16c-4-6-8-8-8-8l-4 6c-1.5 2-4.5 2-4.5 2S21.5 16 20 14L16 8Z" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2" strokeLinejoin="round"/>
    <circle cx="24" cy="11" r="3" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2"/>
  </svg>
);

const SneakerIcon = () => (
  <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
    <path d="M6 30c0 0 2-8 8-10l6-2 10 2 8-4 4 4-4 4-4-2-8 4H10l-2 4H6V30Z" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2" strokeLinejoin="round"/>
    <path d="M10 36h28l2-4H8l2 4Z" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2" strokeLinejoin="round"/>
  </svg>
);

const CapIcon = () => (
  <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
    <path d="M10 26C10 18 16 12 24 12S38 18 38 26H10Z" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2"/>
    <path d="M8 26h32v4a2 2 0 01-2 2H10a2 2 0 01-2-2V26Z" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2"/>
    <path d="M38 28l4 2-2 4-4-2" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2" strokeLinejoin="round"/>
    <path d="M20 14v6" stroke="#c6ff2c" strokeWidth="1.2" strokeLinecap="round"/>
  </svg>
);

const JacketIcon = () => (
  <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
    <path d="M18 6l-10 8-4 14h8V42h24V28h8L40 14 30 6l-6 8-6-8Z" fill="#1e2530" stroke="#c6ff2c" strokeWidth="1.2" strokeLinejoin="round"/>
    <path d="M24 14v28" stroke="#c6ff2c" strokeWidth="1.2" strokeLinecap="round"/>
  </svg>
);

const floatCards = [
  { cls: "fc--tl", Icon: HoodieIcon,  brand: "Stüssy",      cat: "Hoodie",    conf: 96 },
  { cls: "fc--tr", Icon: SneakerIcon, brand: "Nike",         cat: "Sneakers",  conf: 91 },
  { cls: "fc--bl", Icon: JacketIcon,  brand: "Carhartt WIP", cat: "Jacket",    conf: 83 },
  { cls: "fc--br", Icon: CapIcon,     brand: "Supreme",      cat: "Cap",       conf: 88 },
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
          {floatCards.map(({ cls, Icon, brand, cat, conf }) => (
            <div key={brand} className={`fc ${cls}`}>
              <div className="fc__img"><Icon /></div>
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
