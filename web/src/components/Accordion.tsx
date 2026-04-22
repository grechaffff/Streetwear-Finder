import type { PropsWithChildren } from 'react';

interface AccordionProps extends PropsWithChildren {
  title: string;
  subtitle?: string;
  isOpen: boolean;
  onToggle: () => void;
}

export function Accordion({ title, subtitle, isOpen, onToggle, children }: AccordionProps) {
  return (
    <section className="accordion-card">
      <button className="accordion-trigger" type="button" onClick={onToggle}>
        <div>
          <h3>{title}</h3>
          {subtitle ? <p>{subtitle}</p> : null}
        </div>
        <span className={isOpen ? 'accordion-arrow open' : 'accordion-arrow'}>⌄</span>
      </button>
      {isOpen ? <div className="accordion-body">{children}</div> : null}
    </section>
  );
}
