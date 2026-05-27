import type { StoreLink } from '../types';
import { openExternal, hapticLight } from '../lib/tg';

interface StoreCardProps {
  store: StoreLink;
}

export function StoreCard({ store }: StoreCardProps) {
  const handleClick = (e: React.MouseEvent<HTMLAnchorElement>) => {
    e.preventDefault();
    hapticLight();
    openExternal(store.url);
  };

  return (
    <a className="store-card" href={store.url} onClick={handleClick} rel="noreferrer">
      <div className="store-meta">
        <span className="store-type">{store.type}</span>
        <span className="store-label">{store.label}</span>
      </div>
      <div className="store-body">
        <div>
          <h3>{store.name}</h3>
          <p>Открыть предложение</p>
        </div>
        {store.price && <strong>{store.price}</strong>}
      </div>
    </a>
  );
}
