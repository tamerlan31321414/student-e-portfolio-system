import type { ReactNode } from 'react';

export type BadgeVariant = 'neutral' | 'accent' | 'success' | 'danger' | 'ink';

export interface BadgeProps {
  variant?: BadgeVariant;
  className?: string;
  children: ReactNode;
}

const VARIANT_CLASSES: Record<BadgeVariant, string> = {
  neutral:
    'bg-[var(--color-surface-subtle)] text-[var(--color-ink-secondary)] border-[var(--color-border)]',
  accent:
    'bg-[var(--color-accent-subtle)] text-[var(--color-accent)] border-[var(--color-accent-border)]',
  success:
    'bg-[var(--color-success-bg)] text-[var(--color-success)] border-[var(--color-success-border)]',
  danger:
    'bg-[var(--color-danger-bg)] text-[var(--color-danger)] border-[var(--color-danger-border)]',
  ink: 'bg-[var(--color-ink)] text-[var(--color-ink-inverse)] border-[var(--color-ink)]',
};

export function Badge({ variant = 'neutral', className = '', children }: BadgeProps) {
  return (
    <span
      className={[
        'inline-flex items-center gap-1.5 border px-2 py-0.5 rounded-[var(--radius-xs)]',
        'font-mono-meta whitespace-nowrap',
        VARIANT_CLASSES[variant],
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      {children}
    </span>
  );
}
