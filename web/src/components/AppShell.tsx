import type { PropsWithChildren, ReactNode } from 'react';

interface AppShellProps extends PropsWithChildren {
  title?: string;
  subtitle?: string;
  onBack?: () => void;
  rightSlot?: ReactNode;
}

export function AppShell({ title, subtitle, onBack, rightSlot, children }: AppShellProps) {
  return (
    <div className="app-frame">
      <div className="app-noise" />
      <header className="app-topbar">
        <div className="topbar-side">
          {onBack ? (
            <button className="ghost-icon-button" type="button" onClick={onBack} aria-label="Назад">
              ←
            </button>
          ) : (
            <div className="ghost-icon-placeholder" />
          )}
        </div>
        <div className="topbar-center">
          {title ? <p className="eyebrow">{title}</p> : null}
          {subtitle ? <h1 className="screen-title">{subtitle}</h1> : null}
        </div>
        <div className="topbar-side align-right">{rightSlot}</div>
      </header>
      <main className="app-content">{children}</main>
    </div>
  );
}
