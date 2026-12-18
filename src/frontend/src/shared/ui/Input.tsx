import {
  forwardRef,
  type InputHTMLAttributes,
  type SelectHTMLAttributes,
  type ReactNode,
} from 'react';

interface FieldWrapperProps {
  id: string;
  label: string;
  hint?: string;
  error?: string;
  children: ReactNode;
}

function FieldWrapper({ id, label, hint, error, children }: FieldWrapperProps) {
  return (
    <div className="space-y-1.5">
      <div className="flex items-baseline justify-between gap-2">
        <label htmlFor={id} className="font-mono-meta text-[var(--color-ink-secondary)]">
          {label}
        </label>
        {hint && (
          <span className="font-mono text-[11px] text-[var(--color-ink-muted)]">{hint}</span>
        )}
      </div>
      {children}
      {error && (
        <p role="alert" className="text-xs text-[var(--color-danger)]">
          {error}
        </p>
      )}
    </div>
  );
}

const BASE_CONTROL_CLASSES = [
  'block w-full h-10 px-3 text-sm bg-[var(--color-surface)] text-[var(--color-ink)]',
  'border rounded-[var(--radius-xs)] placeholder:text-[var(--color-ink-muted)]',
  'transition-colors duration-[var(--duration-fast)]',
  'focus:outline-none focus:border-[var(--color-border-strong)]',
].join(' ');

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  hint?: string;
  error?: string;
}

export const Input = forwardRef<HTMLInputElement, InputProps>(function Input(
  { id, label, hint, error, className = '', ...rest },
  ref
) {
  const fieldId = id || rest.name || label.toLowerCase().replace(/\s+/g, '-');

  return (
    <FieldWrapper id={fieldId} label={label} hint={hint} error={error}>
      <input
        ref={ref}
        id={fieldId}
        className={[
          BASE_CONTROL_CLASSES,
          error ? 'border-[var(--color-danger)]' : 'border-[var(--color-border)]',
          className,
        ].join(' ')}
        {...rest}
      />
    </FieldWrapper>
  );
});

export interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label: string;
  hint?: string;
  error?: string;
}

export const Select = forwardRef<HTMLSelectElement, SelectProps>(function Select(
  { id, label, hint, error, className = '', children, ...rest },
  ref
) {
  const fieldId = id || rest.name || label.toLowerCase().replace(/\s+/g, '-');

  return (
    <FieldWrapper id={fieldId} label={label} hint={hint} error={error}>
      <select
        ref={ref}
        id={fieldId}
        className={[
          BASE_CONTROL_CLASSES,
          'cursor-pointer',
          error ? 'border-[var(--color-danger)]' : 'border-[var(--color-border)]',
          className,
        ].join(' ')}
        {...rest}
      >
        {children}
      </select>
    </FieldWrapper>
  );
});
