import type { SimilarItem } from '../types';

interface SimilarItemCardProps {
  item: SimilarItem;
}

export function SimilarItemCard({ item }: SimilarItemCardProps) {
  const clickable = !!item.shopUrl;
  const Tag: any = clickable ? 'a' : 'article';
  const tagProps = clickable
    ? { href: item.shopUrl, target: '_blank', rel: 'noopener noreferrer' }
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
