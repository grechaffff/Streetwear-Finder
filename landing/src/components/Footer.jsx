import React from "react";
import "./Footer.css";

const TG_URL = "https://t.me/streetwearfinder_bot";
const SUPPORT_EMAIL = "support@streetwearfinder.org";

export default function Footer() {
  return (
    <footer id="contacts" className="footer">
      <div className="inner footer__top">
        <div className="footer__brand">
          <a href="/" className="footer__logo">
            <div className="footer__logo-mark">
              <svg width="13" height="17" viewBox="0 0 13 17" fill="none">
                <path d="M6.5 0L2 8.5H5.5L4 17 11 8.5H7.5L10 0H6.5Z" fill="#c6ff2c"/>
              </svg>
            </div>
            <div className="footer__logo-text">
              <span>STREETWEAR</span>
              <span>FINDER</span>
            </div>
          </a>
          <p className="footer__tagline">Узнай бренд по фото — найди, где купить.</p>
          <a href={`mailto:${SUPPORT_EMAIL}`} className="footer__email">{SUPPORT_EMAIL}</a>
        </div>

        <nav className="footer__nav">
          <span className="footer__nav-title">Сервис</span>
          <a href="#how">Как работает</a>
          <a href="#features">Возможности</a>
          <a href="#faq">FAQ</a>
        </nav>

        <nav className="footer__nav">
          <span className="footer__nav-title">Документы</span>
          <a href="/about">О сервисе</a>
          <a href="/privacy">Конфиденциальность</a>
          <a href="/terms">Условия</a>
          <a href="/contact">Контакты</a>
        </nav>

        <a href={TG_URL} className="footer__cta btn-green" target="_blank" rel="noreferrer">
          <svg width="17" height="17" viewBox="0 0 20 20" fill="none">
            <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#05070a"/>
          </svg>
          Открыть в Telegram
        </a>
      </div>

      <div className="inner footer__bottom">
        <p className="footer__copy">© 2026 Streetwear Finder. Все права защищены.</p>
        <a href={TG_URL} className="footer__tg" target="_blank" rel="noreferrer">
          <svg width="14" height="14" viewBox="0 0 20 20" fill="none">
            <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#c6ff2c"/>
          </svg>
          @streetwearfinder_bot
        </a>
      </div>
    </footer>
  );
}
