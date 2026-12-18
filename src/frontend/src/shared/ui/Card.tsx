import type { ReactNode } from 'react';

export interface CardProps {
  index?: string;
  title?: string;
  subtitle?: string;
  action?: ReactNode;
  padded?: boolean;
  className?: string;
  children: ReactNode;
}

export function Card({
  index,
  title,
  subtitle,
  action,
  padded = true,
  className = '',
  children,
}: CardProps) {
  const hasHeader = Boolean(index || title || subtitle || action);

  return (
    <section
      className={[
        'bg-[var(--color-surface)] border border-[var(--color-border)] rounded-[var(--radius-sm)]',
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      {hasHeader && (
        <header className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--color-border)] px-5 py-4">
          <div className="flex items-baseline gap-3">
            {index && (
              <span className="font-mono text-xs text-[var(--color-ink-muted)]">{index}</span>
            )}
            <div>
              {title && (
                <h2 className="text-sm font-medium tracking-[-0.01em] text-[var(--color-ink)]">
                  {title}
                </h2>
              )}
              {subtitle && (
                <p className="mt-0.5 font-mono text-[11px] text-[var(--color-ink-muted)]">
                  {subtitle}
                </p>
              )}
            </div>
          </div>
          {action && <div className="shrink-0">{action}</div>}
        </header>
      )}
      <div className={padded ? 'p-5' : ''}>{children}</div>
    </section>
  );
}
