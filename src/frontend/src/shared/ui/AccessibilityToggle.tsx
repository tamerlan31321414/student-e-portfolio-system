import { useAccessibility } from './AccessibilityContext';

export interface AccessibilityToggleProps {
  className?: string;
}

export function AccessibilityToggle({ className = '' }: AccessibilityToggleProps) {
  const { isHighContrast, toggleHighContrast } = useAccessibility();

  return (
    <button
      type="button"
      onClick={toggleHighContrast}
      aria-pressed={isHighContrast}
      aria-label={
        isHighContrast
          ? 'Disable high-contrast accessibility mode'
          : 'Enable high-contrast accessibility mode'
      }
      title="Версия для слабовидящих / Accessibility mode"
      className={[
        'inline-flex h-8 items-center gap-2 border px-2.5 rounded-[var(--radius-xs)]',
        'font-mono text-[11px] uppercase tracking-[0.06em] transition-colors duration-[var(--duration-fast)]',
        'cursor-pointer select-none whitespace-nowrap',
        isHighContrast
          ? 'bg-[var(--color-accent)] text-[var(--color-ink-inverse)] border-[var(--color-accent)] font-semibold'
          : 'bg-[var(--color-surface)] text-[var(--color-ink)] border-[var(--color-border)] hover:border-[var(--color-accent)] hover:bg-[var(--color-accent-subtle)] hover:text-[var(--color-accent)]',
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      <svg
        aria-hidden="true"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="h-3.5 w-3.5 shrink-0"
      >
        <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z" />
        <circle cx="12" cy="12" r="3" />
      </svg>
      <span className="hidden sm:inline">
        {isHighContrast ? 'Standard View' : 'Accessibility'}
      </span>
      <span className="sm:hidden">{isHighContrast ? 'A11y ON' : 'A11y'}</span>
    </button>
  );
}
