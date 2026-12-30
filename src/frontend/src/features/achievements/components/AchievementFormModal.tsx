import { useEffect, useState, type FormEvent } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { ApiError } from '../../../shared/api/client';
import { Badge, Button, Input, Select } from '../../../shared/ui';
import {
  ACHIEVEMENT_CATEGORIES,
  ACHIEVEMENT_CATEGORY_LABELS,
  type Achievement,
  type AchievementCategory,
  type AchievementPayload,
  type AchievementVisibility,
} from '../types/achievement';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];
const ISO_DATE_REGEX = /^\d{4}-\d{2}-\d{2}$/;

interface AchievementFormValues {
  title: string;
  category: AchievementCategory;
  date: string;
  organization: string;
  visibility: AchievementVisibility;
  description: string;
}

type AchievementFieldErrors = Partial<Record<keyof AchievementFormValues, string>>;

function getTodayIsoDate(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function getInitialValues(achievement: Achievement | null): AchievementFormValues {
  if (!achievement) {
    return {
      title: '',
      category: 'academic',
      date: getTodayIsoDate(),
      organization: '',
      visibility: 'public',
      description: '',
    };
  }

  return {
    title: achievement.title ?? '',
    category: achievement.category ?? 'academic',
    date: achievement.date ?? getTodayIsoDate(),
    organization: achievement.organization ?? '',
    visibility: achievement.visibility ?? 'public',
    description: achievement.description ?? '',
  };
}

function isValidIsoDate(raw: string): boolean {
  if (!ISO_DATE_REGEX.test(raw)) return false;
  const [yearStr, monthStr, dayStr] = raw.split('-');
  const year = Number(yearStr);
  const month = Number(monthStr);
  const day = Number(dayStr);
  const parsed = new Date(Date.UTC(year, month - 1, day));
  return (
    parsed.getUTCFullYear() === year &&
    parsed.getUTCMonth() === month - 1 &&
    parsed.getUTCDate() === day
  );
}

function validateForm(values: AchievementFormValues): AchievementFieldErrors {
  const errors: AchievementFieldErrors = {};

  const title = values.title.trim();
  if (title.length < 2) {
    errors.title = 'Title must contain at least 2 characters.';
  } else if (title.length > 255) {
    errors.title = 'Title must not exceed 255 characters.';
  }

  if (!ACHIEVEMENT_CATEGORIES.includes(values.category)) {
    errors.category = 'Please select a valid achievement category.';
  }

  const dateStr = values.date.trim();
  if (!isValidIsoDate(dateStr)) {
    errors.date = 'Date must be a valid YYYY-MM-DD calendar date.';
  }

  if (values.organization.trim().length > 255) {
    errors.organization = 'Organization must not exceed 255 characters.';
  }

  if (values.visibility !== 'public' && values.visibility !== 'private') {
    errors.visibility = 'Visibility must be either public or private.';
  }

  if (values.description.trim().length > 2000) {
    errors.description = 'Description must not exceed 2000 characters.';
  }

  return errors;
}

export interface AchievementFormModalProps {
  isOpen: boolean;
  achievement: Achievement | null;
  onClose: () => void;
  onSubmit: (payload: AchievementPayload) => Promise<void>;
}

export function AchievementFormModal({
  isOpen,
  achievement,
  onClose,
  onSubmit,
}: AchievementFormModalProps) {
  const isEditing = Boolean(achievement);

  const [form, setForm] = useState<AchievementFormValues>(() => getInitialValues(achievement));
  const [fieldErrors, setFieldErrors] = useState<AchievementFieldErrors>({});
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);

  useEffect(() => {
    if (!isOpen) return;
    setForm(getInitialValues(achievement));
    setFieldErrors({});
    setSubmitError(null);
    setIsSubmitting(false);
  }, [isOpen, achievement]);

  useEffect(() => {
    if (!isOpen) return;

    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape' && !isSubmitting) {
        onClose();
      }
    }

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, isSubmitting, onClose]);

  function updateField<K extends keyof AchievementFormValues>(
    key: K,
    value: AchievementFormValues[K]
  ) {
    setForm((prev) => ({ ...prev, [key]: value }));
    setSubmitError(null);
    if (fieldErrors[key]) {
      setFieldErrors((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
    }
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSubmitError(null);

    const errors = validateForm(form);
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors);
      return;
    }

    const payload: AchievementPayload = {
      title: form.title.trim(),
      category: form.category,
      date: form.date.trim(),
      organization: form.organization.trim(),
      visibility: form.visibility,
      description: form.description.trim(),
    };

    setIsSubmitting(true);
    try {
      await onSubmit(payload);
    } catch (err) {
      if (err instanceof ApiError) {
        setSubmitError(err.message);
      } else {
        setSubmitError('Unable to save achievement. Please verify the backend API is running.');
      }
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <AnimatePresence>
      {isOpen && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center p-4 sm:p-6"
          role="dialog"
          aria-modal="true"
          aria-labelledby="achievement-modal-title"
        >
          {/* Backdrop */}
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            onClick={() => {
              if (!isSubmitting) onClose();
            }}
            className="fixed inset-0 bg-slate-950/40"
          />

          {/* Modal Sheet */}
          <motion.div
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 8 }}
            transition={{ duration: 0.26, ease: EDITORIAL_EASE }}
            className="relative z-10 flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden border border-[var(--color-border-strong)] bg-[var(--color-surface)] rounded-[var(--radius-sm)]"
          >
            {/* Header */}
            <header className="flex items-start justify-between gap-4 border-b border-[var(--color-border)] px-6 py-5">
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono-meta text-[var(--color-ink-muted)]">
                    {isEditing
                      ? `Edit Record // #${String(achievement?.id ?? 0).padStart(4, '0')}`
                      : 'New Record // DIP-16'}
                  </span>
                  <Badge variant="accent">
                    {isEditing ? 'PUT /api/achievements/:id' : 'POST /api/achievements'}
                  </Badge>
                </div>
                <h2
                  id="achievement-modal-title"
                  className="font-editorial mt-2 text-3xl leading-none text-[var(--color-ink)]"
                >
                  {isEditing ? 'Edit Achievement' : 'Add Achievement'}
                </h2>
              </div>

              <button
                type="button"
                disabled={isSubmitting}
                onClick={onClose}
                aria-label="Close modal"
                className="border border-[var(--color-border)] px-2.5 py-1 font-mono text-[11px] uppercase tracking-[0.08em] text-[var(--color-ink-muted)] rounded-[var(--radius-xs)] transition-colors hover:border-[var(--color-border-strong)] hover:text-[var(--color-ink)] disabled:opacity-50 cursor-pointer"
              >
                ESC
              </button>
            </header>

            {/* Body */}
            <form onSubmit={handleSubmit} noValidate className="overflow-y-auto px-6 py-5">
              {submitError && (
                <div
                  role="alert"
                  className="mb-5 border border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] px-4 py-3 text-xs text-[var(--color-danger)] rounded-[var(--radius-xs)]"
                >
                  {submitError}
                </div>
              )}

              <div className="space-y-4">
                <Input
                  id="achievement-title"
                  name="title"
                  label="Title"
                  hint="REQUIRED · 2–255"
                  type="text"
                  required
                  maxLength={255}
                  value={form.title}
                  onChange={(e) => updateField('title', e.target.value)}
                  error={fieldErrors.title}
                  placeholder="1st Place — AITU Hackathon 2026"
                />

                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <Select
                    id="achievement-category"
                    name="category"
                    label="Category"
                    hint="REQUIRED"
                    value={form.category}
                    onChange={(e) => updateField('category', e.target.value as AchievementCategory)}
                    error={fieldErrors.category}
                  >
                    {ACHIEVEMENT_CATEGORIES.map((cat) => (
                      <option key={cat} value={cat}>
                        {ACHIEVEMENT_CATEGORY_LABELS[cat]}
                      </option>
                    ))}
                  </Select>

                  <Input
                    id="achievement-date"
                    name="date"
                    label="Date"
                    hint="REQUIRED · YYYY-MM-DD"
                    type="date"
                    required
                    value={form.date}
                    onChange={(e) => updateField('date', e.target.value)}
                    error={fieldErrors.date}
                  />

                  <Input
                    id="achievement-organization"
                    name="organization"
                    label="Organization"
                    hint="OPTIONAL · MAX 255"
                    type="text"
                    maxLength={255}
                    value={form.organization}
                    onChange={(e) => updateField('organization', e.target.value)}
                    error={fieldErrors.organization}
                    placeholder="Astana IT University"
                  />

                  <Select
                    id="achievement-visibility"
                    name="visibility"
                    label="Visibility"
                    hint="DEFAULT: PUBLIC"
                    value={form.visibility}
                    onChange={(e) =>
                      updateField('visibility', e.target.value as AchievementVisibility)
                    }
                    error={fieldErrors.visibility}
                  >
                    <option value="public">Public</option>
                    <option value="private">Private</option>
                  </Select>
                </div>

                {/* Description Textarea */}
                <div className="space-y-1.5">
                  <div className="flex items-baseline justify-between gap-2">
                    <label
                      htmlFor="achievement-description"
                      className="font-mono-meta text-[var(--color-ink-secondary)]"
                    >
                      Description
                    </label>
                    <span
                      className={[
                        'font-mono text-[11px]',
                        form.description.trim().length > 2000
                          ? 'text-[var(--color-danger)]'
                          : 'text-[var(--color-ink-muted)]',
                      ].join(' ')}
                    >
                      {form.description.length} / 2000
                    </span>
                  </div>
                  <textarea
                    id="achievement-description"
                    name="description"
                    rows={4}
                    maxLength={2000}
                    value={form.description}
                    onChange={(e) => updateField('description', e.target.value)}
                    placeholder="Summarize your role, key outcomes, or recognition received."
                    className={[
                      'block w-full px-3 py-2.5 text-sm bg-[var(--color-surface)] text-[var(--color-ink)]',
                      'border rounded-[var(--radius-xs)] placeholder:text-[var(--color-ink-muted)]',
                      'transition-colors duration-[var(--duration-fast)] resize-y',
                      'focus:outline-none focus:border-[var(--color-border-strong)]',
                      fieldErrors.description
                        ? 'border-[var(--color-danger)]'
                        : 'border-[var(--color-border)]',
                    ].join(' ')}
                  />
                  {fieldErrors.description && (
                    <p role="alert" className="text-xs text-[var(--color-danger)]">
                      {fieldErrors.description}
                    </p>
                  )}
                </div>
              </div>

              {/* Footer Actions */}
              <div className="mt-6 flex flex-col-reverse items-stretch justify-end gap-2.5 border-t border-[var(--color-border)] pt-5 sm:flex-row sm:items-center">
                <Button
                  type="button"
                  variant="secondary"
                  size="md"
                  disabled={isSubmitting}
                  onClick={onClose}
                >
                  Cancel
                </Button>
                <Button
                  type="submit"
                  variant="primary"
                  size="md"
                  loading={isSubmitting}
                  loadingText={isEditing ? 'Saving...' : 'Creating...'}
                  trailingArrow
                >
                  {isEditing ? 'Save Changes' : 'Create Achievement'}
                </Button>
              </div>
            </form>
          </motion.div>
        </div>
      )}
    </AnimatePresence>
  );
}
