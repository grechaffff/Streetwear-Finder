import type { SimilarItem } from '../types';
import { openExternal, hapticLight } from '../lib/tg';
import { logEvent } from '../api/client';

interface SimilarItemCardProps {
  item: SimilarItem;
  queryId?: number;
}

export function SimilarItemCard({ item, queryId }: SimilarItemCardProps) {
  const clickable = !!item.shopUrl;
  const handleClick = (e: React.MouseEvent<HTMLAnchorElement>) => {
    if (!item.shopUrl) return;
    e.preventDefault();
    hapticLight();
    logEvent('shop_click', item.reason || item.brand, queryId, {
      similar_item: item.id,
      url: item.shopUrl,
    });
    openExternal(item.shopUrl);
  };

  const Tag: any = clickable ? 'a' : 'article';
  const tagProps = clickable
    ? { href: item.shopUrl, onClick: handleClick, rel: 'noopener noreferrer' }
    : {};

  return (
    <Tag className="similar-card" {...tagProps}>
      <div className="similar-thumb">
        {item.imageUrl ? (
          <img src={item.imageUrl} alt={item.title} loading="lazy" />
        ) : (
          <span>{item.brand.slice(0, 2).toUpperCase()}</span>
        )}
      </div>
      <div className="similar-copy">
        <strong>{item.brand}</strong>
        <h4>{item.title}</h4>
        {item.reason && item.reason !== item.brand && <p>{item.reason}</p>}
      </div>
      <div className="similar-price">{item.price}</div>
    </Tag>
  );
}
