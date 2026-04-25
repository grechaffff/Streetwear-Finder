import React from "react";
import "./Marquee.css";

const brands = [
  "NIKE", "SUPREME", "THE NORTH FACE", "ADIDAS", "PALACE",
  "STÜSSY", "OFF-WHITE", "STONE ISLAND", "CARHARTT WIP",
  "KITH", "A-COLD-WALL*", "FEAR OF GOD", "ESSENTIALS",
  "NEW BALANCE", "ARCTERYX", "JORDAN", "BALENCIAGA",
];

function Track() {
  return (
    <div className="mq__track" aria-hidden="true">
      {brands.map((b) => (
        <span key={b} className="mq__item">
          {b}
          <span className="mq__sep">·</span>
        </span>
      ))}
    </div>
  );
}

export default function Marquee() {
  return (
    <div className="mq" aria-label="Поддерживаемые бренды">
      <div className="mq__belt">
        <Track />
        <Track />
      </div>
    </div>
  );
}
