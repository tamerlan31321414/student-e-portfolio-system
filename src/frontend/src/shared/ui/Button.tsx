import { useState, type ButtonHTMLAttributes, type ReactNode } from 'react';
import { motion } from 'framer-motion';

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger';
export type ButtonSize = 'sm' | 'md' | 'lg';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  fullWidth?: boolean;
  loading?: boolean;
  loadingText?: string;
  /** Enables the editorial vertical roll-text animation on hover/focus. */
  roll?: boolean;
  trailingArrow?: boolean;
  children: ReactNode;
}

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  primary:
    'bg-[var(--color-accent)] text-[var(--color-ink-inverse)] border-[var(--color-accent)] hover:bg-[var(--color-accent-hover)] hover:border-[var(--color-accent-hover)]',
  secondary:
    'bg-[var(--color-surface)] text-[var(--color-ink)] border-[var(--color-border-strong)] hover:bg-[var(--color-surface-subtle)]',
  ghost:
    'bg-transparent text-[var(--color-ink-secondary)] border-transparent hover:bg-[var(--color-surface-subtle)] hover:text-[var(--color-ink)]',
  danger:
    'bg-[var(--color-surface)] text-[var(--color-danger)] border-[var(--color-danger-border)] hover:bg-[var(--color-danger-bg)] hover:border-[var(--color-danger)]',
};

const SIZE_CLASSES: Record<ButtonSize, string> = {
  sm: 'h-8 px-3 text-xs',
  md: 'h-10 px-4 text-sm',
  lg: 'h-11 px-5 text-sm',
};

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

export function Button({
  variant = 'primary',
  size = 'md',
  fullWidth = false,
  loading = false,
  loadingText,
  roll,
  trailingArrow = false,
  disabled,
  className = '',
  children,
  onMouseEnter,
  onMouseLeave,
  onFocus,
  onBlur,
  ...rest
}: ButtonProps) {
  const [active, setActive] = useState(false);

  const isDisabled = Boolean(disabled || loading);
  const enableRoll = (roll ?? (variant === 'primary' || variant === 'secondary')) && !isDisabled;
  const label = loading && loadingText ? loadingText : children;

  return (
    <button
      disabled={isDisabled}
      onMouseEnter={(e) => {
        setActive(true);
        onMouseEnter?.(e);
      }}
      onMouseLeave={(e) => {
        setActive(false);
        onMouseLeave?.(e);
      }}
      onFocus={(e) => {
        setActive(true);
        onFocus?.(e);
      }}
      onBlur={(e) => {
        setActive(false);
        onBlur?.(e);
      }}
      className={[
        'group inline-flex items-center justify-center gap-2 border font-medium tracking-[-0.01em]',
        'rounded-[var(--radius-xs)] transition-colors duration-[var(--duration-base)]',
        'focus-visible:outline-1 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-accent)]',
        'disabled:cursor-not-allowed disabled:opacity-50 cursor-pointer select-none',
        VARIANT_CLASSES[variant],
        SIZE_CLASSES[size],
        fullWidth ? 'w-full' : '',
        className,
      ]
        .filter(Boolean)
        .join(' ')}
      {...rest}
    >
      {enableRoll ? (
        <span className="relative inline-flex h-[1.25em] overflow-hidden leading-[1.25em]">
          <motion.span
            className="inline-flex items-center"
            animate={{ y: active ? '-105%' : '0%' }}
            transition={{ duration: 0.28, ease: EDITORIAL_EASE }}
          >
            {label}
          </motion.span>
          <motion.span
            aria-hidden="true"
            className="absolute inset-0 inline-flex items-center justify-center"
            initial={{ y: '105%' }}
            animate={{ y: active ? '0%' : '105%' }}
            transition={{ duration: 0.28, ease: EDITORIAL_EASE }}
          >
            {label}
          </motion.span>
        </span>
      ) : (
        <span className="inline-flex items-center">{label}</span>
      )}

      {trailingArrow && !loading && (
        <motion.span
          aria-hidden="true"
          className="font-mono text-xs leading-none"
          animate={{ x: active && !isDisabled ? 2 : 0, y: active && !isDisabled ? -1 : 0 }}
          transition={{ duration: 0.22, ease: EDITORIAL_EASE }}
        >
          ↗
        </motion.span>
      )}
    </button>
  );
}
