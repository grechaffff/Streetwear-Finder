import React from "react";
import "./Footer.css";

export default function Footer() {
  return (
    <footer id="contacts" className="footer">
      <div className="footer__inner">
        <div className="footer__logo">
          <div className="footer__logo-box">SF</div>
          <div className="footer__logo-text">
            <span>STREETWEAR</span>
            <span>FINDER</span>
          </div>
        </div>

        <p className="footer__copy">© 2026 Streetwear Finder. Все права защищены.</p>

        <a
          href="https://t.me/streetwearfinder_bot"
          className="footer__tg"
          target="_blank"
          rel="noreferrer"
        >
          <svg width="16" height="16" viewBox="0 0 20 20" fill="none">
            <path d="M10 0C4.48 0 0 4.48 0 10s4.48 10 10 10 10-4.48 10-10S15.52 0 10 0zm4.93 6.47-1.67 7.87c-.12.54-.45.67-.91.42l-2.52-1.86-1.22 1.17c-.13.13-.25.25-.51.25l.18-2.58 4.67-4.22c.2-.18-.04-.28-.32-.1L5.6 12.26 3.1 11.5c-.54-.17-.55-.54.11-.8l9.67-3.73c.45-.16.84.11.7.8z" fill="#c6ff2c"/>
          </svg>
          @streetwearfinder_bot
        </a>
      </div>
    </footer>
  );
}
