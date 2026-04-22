import type { StoreLink } from '../types';

interface StoreCardProps {
  store: StoreLink;
}

export function StoreCard({ store }: StoreCardProps) {
  return (
    <a className="store-card" href={store.url} target="_blank" rel="noreferrer">
      <div className="store-meta">
        <span className="store-type">{store.type}</span>
        <span className="store-label">{store.label}</span>
      </div>
      <div className="store-body">
        <div>
          <h3>{store.name}</h3>
          <p>Открыть предложение</p>
        </div>
        <strong>{store.price}</strong>
      </div>
    </a>
  );
}
