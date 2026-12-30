import { useEffect, useState } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { ApiError } from '../../../shared/api/client';
import { Badge, Button } from '../../../shared/ui';
import { ACHIEVEMENT_CATEGORY_LABELS, type Achievement } from '../types/achievement';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

export interface DeleteAchievementModalProps {
  achievement: Achievement | null;
  onClose: () => void;
  onConfirm: (id: number) => Promise<void>;
}

export function DeleteAchievementModal({
  achievement,
  onClose,
  onConfirm,
}: DeleteAchievementModalProps) {
  const isOpen = Boolean(achievement);
  const [isDeleting, setIsDeleting] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!isOpen) return;
    setIsDeleting(false);
    setError(null);
  }, [isOpen, achievement]);

  useEffect(() => {
    if (!isOpen) return;

    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape' && !isDeleting) {
        onClose();
      }
    }

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, isDeleting, onClose]);

  async function handleConfirm() {
    if (!achievement) return;
    setError(null);
    setIsDeleting(true);

    try {
      await onConfirm(achievement.id);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Unable to delete achievement. Please verify the backend API is running.');
      }
    } finally {
      setIsDeleting(false);
    }
  }

  return (
    <AnimatePresence>
      {achievement && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center p-4 sm:p-6"
          role="alertdialog"
          aria-modal="true"
          aria-labelledby="delete-achievement-title"
          aria-describedby="delete-achievement-description"
        >
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            onClick={() => {
              if (!isDeleting) onClose();
            }}
            className="fixed inset-0 bg-slate-950/40"
          />

          <motion.div
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 8 }}
            transition={{ duration: 0.24, ease: EDITORIAL_EASE }}
            className="relative z-10 w-full max-w-md border border-[var(--color-border-strong)] bg-[var(--color-surface)] rounded-[var(--radius-sm)]"
          >
            <header className="flex items-start justify-between gap-4 border-b border-[var(--color-border)] px-6 py-5">
              <div>
                <div className="flex items-center gap-2">
                  <span className="font-mono-meta text-[var(--color-danger)]">
                    Confirm Deletion
                  </span>
                  <Badge variant="danger">
                    #{String(achievement.id).padStart(4, '0')}
                  </Badge>
                </div>
                <h2
                  id="delete-achievement-title"
                  className="font-editorial mt-2 text-3xl leading-none text-[var(--color-ink)]"
                >
                  Delete Achievement
                </h2>
              </div>

              <button
                type="button"
                disabled={isDeleting}
                onClick={onClose}
                aria-label="Close confirmation"
                className="border border-[var(--color-border)] px-2.5 py-1 font-mono text-[11px] uppercase tracking-[0.08em] text-[var(--color-ink-muted)] rounded-[var(--radius-xs)] transition-colors hover:border-[var(--color-border-strong)] hover:text-[var(--color-ink)] disabled:opacity-50 cursor-pointer"
              >
                ESC
              </button>
            </header>

            <div className="space-y-4 px-6 py-5">
              {error && (
                <div
                  role="alert"
                  className="border border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] px-4 py-3 text-xs text-[var(--color-danger)] rounded-[var(--radius-xs)]"
                >
                  {error}
                </div>
              )}

              <p
                id="delete-achievement-description"
                className="text-sm leading-relaxed text-[var(--color-ink-secondary)]"
              >
                This action permanently removes the achievement record and any attached supporting
                files. It cannot be undone.
              </p>

              <div className="border border-[var(--color-border)] bg-[var(--color-bg)] p-4 rounded-[var(--radius-xs)]">
                <p className="text-sm font-medium text-[var(--color-ink)]">{achievement.title}</p>
                <div className="mt-1.5 flex flex-wrap items-center gap-2 font-mono text-[11px] text-[var(--color-ink-muted)]">
                  <span>{achievement.date}</span>
                  <span aria-hidden="true">/</span>
                  <span>
                    {ACHIEVEMENT_CATEGORY_LABELS[achievement.category] ?? achievement.category}
                  </span>
                  {achievement.files?.length > 0 && (
                    <>
                      <span aria-hidden="true">/</span>
                      <span>
                        {achievement.files.length}{' '}
                        {achievement.files.length === 1 ? 'FILE' : 'FILES'}
                      </span>
                    </>
                  )}
                </div>
              </div>

              <div className="flex flex-col-reverse items-stretch justify-end gap-2.5 border-t border-[var(--color-border)] pt-4 sm:flex-row sm:items-center">
                <Button
                  type="button"
                  variant="secondary"
                  size="md"
                  disabled={isDeleting}
                  onClick={onClose}
                >
                  Cancel
                </Button>
                <Button
                  type="button"
                  variant="danger"
                  size="md"
                  loading={isDeleting}
                  loadingText="Deleting..."
                  onClick={() => void handleConfirm()}
                >
                  Delete Achievement
                </Button>
              </div>
            </div>
          </motion.div>
        </div>
      )}
    </AnimatePresence>
  );
}
