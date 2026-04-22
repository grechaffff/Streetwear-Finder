import type { SimilarItem } from '../types';

interface SimilarItemCardProps {
  item: SimilarItem;
}

export function SimilarItemCard({ item }: SimilarItemCardProps) {
  return (
    <article className="similar-card">
      <div className="similar-thumb">{item.brand.slice(0, 2).toUpperCase()}</div>
      <div className="similar-copy">
        <strong>{item.brand}</strong>
        <h4>{item.title}</h4>
        <p>{item.reason}</p>
      </div>
      <div className="similar-price">{item.price}</div>
    </article>
  );
}
