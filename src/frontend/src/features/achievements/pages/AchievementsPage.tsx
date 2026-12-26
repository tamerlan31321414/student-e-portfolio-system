import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { motion } from 'framer-motion';
import { ApiError } from '../../../shared/api/client';
import { Badge, Button, Card, Input, Select } from '../../../shared/ui';
import { useAuth } from '../../auth';
import {
  createAchievement,
  deleteAchievement,
  getAchievements,
  updateAchievement,
} from '../api/achievementsApi';
import { AchievementFormModal } from '../components/AchievementFormModal';
import { DeleteAchievementModal } from '../components/DeleteAchievementModal';
import {
  ACHIEVEMENT_CATEGORIES,
  ACHIEVEMENT_CATEGORY_LABELS,
  type Achievement,
  type AchievementCategory,
  type AchievementPayload,
  type AchievementVisibility,
} from '../types/achievement';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

function formatAchievementDate(isoDate: string): string {
  if (!isoDate) return '—';
  const parsed = new Date(`${isoDate}T00:00:00Z`);
  if (Number.isNaN(parsed.getTime())) return isoDate;
  return new Intl.DateTimeFormat('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    timeZone: 'UTC',
  })
    .format(parsed)
    .toUpperCase();
}

export function AchievementsPage() {
  const { token } = useAuth();

  const [achievements, setAchievements] = useState<Achievement[]>([]);
  const [total, setTotal] = useState<number>(0);

  const [category, setCategory] = useState<AchievementCategory | ''>('');
  const [visibility, setVisibility] = useState<AchievementVisibility | ''>('');
  const [searchInput, setSearchInput] = useState<string>('');
  const [debouncedSearch, setDebouncedSearch] = useState<string>('');

  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);
  const [statusMessage, setStatusMessage] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState<number>(0);

  const [isFormOpen, setIsFormOpen] = useState<boolean>(false);
  const [editingAchievement, setEditingAchievement] = useState<Achievement | null>(null);
  const [deletingAchievement, setDeletingAchievement] = useState<Achievement | null>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedSearch(searchInput.trim());
    }, 300);

    return () => window.clearTimeout(timer);
  }, [searchInput]);

  const loadAchievements = useCallback(async () => {
    if (!token) {
      setIsLoading(false);
      setError('Authentication token is missing. Please sign in again.');
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const response = await getAchievements(token, {
        category,
        visibility,
        search: debouncedSearch,
      });
      setAchievements(response.achievements ?? []);
      setTotal(response.total ?? response.achievements?.length ?? 0);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Unable to load achievements. Please verify the backend API is running.');
      }
    } finally {
      setIsLoading(false);
    }
  }, [token, category, visibility, debouncedSearch]);

  useEffect(() => {
    let active = true;

    async function run() {
      if (!token) {
        if (active) {
          setIsLoading(false);
          setError('Authentication token is missing. Please sign in again.');
        }
        return;
      }

      if (active) {
        setIsLoading(true);
        setError(null);
      }

      try {
        const response = await getAchievements(token, {
          category,
          visibility,
          search: debouncedSearch,
        });
        if (active) {
          setAchievements(response.achievements ?? []);
          setTotal(response.total ?? response.achievements?.length ?? 0);
        }
      } catch (err) {
        if (active) {
          if (err instanceof ApiError) {
            setError(err.message);
          } else {
            setError('Unable to load achievements. Please verify the backend API is running.');
          }
        }
      } finally {
        if (active) {
          setIsLoading(false);
        }
      }
    }

    void run();

    return () => {
      active = false;
    };
  }, [token, category, visibility, debouncedSearch, reloadTick]);

  const hasActiveFilters = Boolean(category || visibility || searchInput.trim());

  function handleResetFilters() {
    setCategory('');
    setVisibility('');
    setSearchInput('');
    setDebouncedSearch('');
  }

  function handleSearchSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const trimmed = searchInput.trim();
    if (trimmed === debouncedSearch) {
      setReloadTick((prev) => prev + 1);
    } else {
      setDebouncedSearch(trimmed);
    }
  }

  function handleOpenCreate() {
    setStatusMessage(null);
    setEditingAchievement(null);
    setIsFormOpen(true);
  }

  function handleOpenEdit(item: Achievement) {
    setStatusMessage(null);
    setEditingAchievement(item);
    setIsFormOpen(true);
  }

  function handleCloseForm() {
    setIsFormOpen(false);
    setEditingAchievement(null);
  }

  async function handleFormSubmit(payload: AchievementPayload) {
    if (!token) {
      throw new ApiError('Authentication token is missing. Please sign in again.', 401);
    }

    if (editingAchievement) {
      const response = await updateAchievement(token, editingAchievement.id, payload);
      setIsFormOpen(false);
      setEditingAchievement(null);
      setStatusMessage(`Achievement "${response.achievement.title}" updated.`);
      setReloadTick((prev) => prev + 1);
    } else {
      const response = await createAchievement(token, payload);
      setIsFormOpen(false);
      setStatusMessage(`Achievement "${response.achievement.title}" added to your portfolio.`);
      setReloadTick((prev) => prev + 1);
    }
  }

  async function handleConfirmDelete(id: number) {
    if (!token) {
      throw new ApiError('Authentication token is missing. Please sign in again.', 401);
    }

    const deletedTitle = deletingAchievement?.title;
    await deleteAchievement(token, id);
    setDeletingAchievement(null);
    setStatusMessage(
      deletedTitle ? `Achievement "${deletedTitle}" deleted.` : 'Achievement deleted.'
    );
    setReloadTick((prev) => prev + 1);
  }

  return (
    <div className="space-y-8">
      {/* Editorial Header */}
      <header className="flex flex-col justify-between gap-6 border-b border-[var(--color-border)] pb-6 sm:flex-row sm:items-end">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="font-mono-meta text-[var(--color-ink-muted)]">
              Section 02 // Achievements
            </span>
            <Badge variant="accent">DIP-16</Badge>
            {!isLoading && !error && (
              <Badge variant="neutral">
                {total} {total === 1 ? 'Record' : 'Records'}
              </Badge>
            )}
          </div>
          <h1 className="font-editorial mt-3 text-4xl leading-tight text-[var(--color-ink)] sm:text-5xl">
            Achievements
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-relaxed text-[var(--color-ink-secondary)]">
            A structured ledger of your academic awards, competitions, certifications, research,
            and project milestones.
          </p>
        </div>

        <div className="shrink-0">
          <Button variant="primary" size="md" trailingArrow onClick={handleOpenCreate}>
            Add Achievement
          </Button>
        </div>
      </header>

      {/* Action Feedback Banner */}
      {statusMessage && (
        <div
          role="status"
          className="flex flex-wrap items-center justify-between gap-3 border border-[var(--color-success-border)] bg-[var(--color-success-bg)] px-4 py-3 text-xs text-[var(--color-success)] rounded-[var(--radius-xs)]"
        >
          <span>{statusMessage}</span>
          <button
            type="button"
            onClick={() => setStatusMessage(null)}
            className="font-mono text-[11px] uppercase tracking-[0.08em] underline underline-offset-4 hover:opacity-80 cursor-pointer"
          >
            Dismiss
          </button>
        </div>
      )}

      {/* Filter & Search Bar */}
      <Card
        index="01"
        title="Filter & Search"
        subtitle="GET /api/achievements?category=&visibility=&search="
        action={
          hasActiveFilters ? (
            <Button variant="ghost" size="sm" onClick={handleResetFilters}>
              Clear Filters
            </Button>
          ) : undefined
        }
      >
        <form
          onSubmit={handleSearchSubmit}
          className="grid grid-cols-1 gap-4 sm:grid-cols-12 sm:items-end"
        >
          <div className="sm:col-span-6">
            <Input
              id="achievements-search"
              name="search"
              label="Search"
              hint="TITLE OR ORGANIZATION"
              type="search"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              placeholder="Hackathon, AWS, Astana IT University..."
            />
          </div>

          <div className="sm:col-span-3">
            <Select
              id="achievements-category"
              name="category"
              label="Category"
              value={category}
              onChange={(e) => setCategory(e.target.value as AchievementCategory | '')}
            >
              <option value="">All categories</option>
              {ACHIEVEMENT_CATEGORIES.map((cat) => (
                <option key={cat} value={cat}>
                  {ACHIEVEMENT_CATEGORY_LABELS[cat]}
                </option>
              ))}
            </Select>
          </div>

          <div className="sm:col-span-3">
            <Select
              id="achievements-visibility"
              name="visibility"
              label="Visibility"
              value={visibility}
              onChange={(e) => setVisibility(e.target.value as AchievementVisibility | '')}
            >
              <option value="">All visibility</option>
              <option value="public">Public</option>
              <option value="private">Private</option>
            </Select>
          </div>
        </form>
      </Card>

      {/* Loading State */}
      {isLoading && (
        <Card index="02" title="Achievement Ledger" subtitle="Loading records...">
          <div className="space-y-4 py-1" aria-busy="true" aria-live="polite">
            {[0, 1, 2].map((row) => (
              <div
                key={row}
                className="flex flex-col gap-2 border-b border-[var(--color-border)] pb-4 last:border-b-0 last:pb-0"
              >
                <div className="flex items-center justify-between gap-4">
                  <div className="h-4 w-56 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
                  <div className="h-5 w-20 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
                </div>
                <div className="h-3 w-40 animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
                <div className="h-3 w-full max-w-lg animate-pulse bg-[var(--color-surface-subtle)] rounded-[var(--radius-xs)]" />
              </div>
            ))}
            <p className="font-mono-meta text-[var(--color-ink-muted)]">
              Retrieving achievement records...
            </p>
          </div>
        </Card>
      )}

      {/* Error State */}
      {!isLoading && error && (
        <div
          role="alert"
          className="border border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] p-5 rounded-[var(--radius-sm)]"
        >
          <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
            <div className="space-y-1">
              <p className="font-mono-meta text-[var(--color-danger)]">
                Failed to load achievements
              </p>
              <p className="text-sm text-[var(--color-danger)]">{error}</p>
            </div>
            <Button variant="secondary" size="sm" onClick={() => void loadAchievements()}>
              Retry
            </Button>
          </div>
        </div>
      )}

      {/* Empty State */}
      {!isLoading && !error && achievements.length === 0 && (
        <motion.div
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.32, ease: EDITORIAL_EASE }}
        >
          <Card
            index="02"
            title="Achievement Ledger"
            subtitle={hasActiveFilters ? 'Filtered result // 0 matches' : '0 records archived'}
          >
            <div className="flex flex-col items-start justify-between gap-5 py-4 sm:flex-row sm:items-center">
              <div className="space-y-1.5">
                <p className="font-editorial text-2xl leading-snug text-[var(--color-ink)]">
                  {hasActiveFilters
                    ? 'No achievements match your current filters.'
                    : 'Your achievement ledger is empty.'}
                </p>
                <p className="max-w-lg text-sm text-[var(--color-ink-secondary)]">
                  {hasActiveFilters
                    ? 'Try broadening your search query, switching categories, or clearing active filters.'
                    : 'Start documenting competitions, certifications, coursework, and research projects in one verified archive.'}
                </p>
              </div>

              <div className="shrink-0">
                {hasActiveFilters ? (
                  <Button variant="secondary" size="md" onClick={handleResetFilters}>
                    Reset Filters
                  </Button>
                ) : (
                  <Button variant="primary" size="md" trailingArrow onClick={handleOpenCreate}>
                    Add Achievement
                  </Button>
                )}
              </div>
            </div>
          </Card>
        </motion.div>
      )}

      {/* Achievements List */}
      {!isLoading && !error && achievements.length > 0 && (
        <motion.div
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.34, ease: EDITORIAL_EASE }}
        >
          <Card
            index="02"
            title="Achievement Ledger"
            subtitle={`Showing ${achievements.length} of ${total} ${total === 1 ? 'record' : 'records'} · Ordered by date`}
            padded={false}
          >
            <ul className="divide-y divide-[var(--color-border)]">
              {achievements.map((item, idx) => {
                const fileCount = item.files?.length ?? 0;
                const categoryLabel =
                  ACHIEVEMENT_CATEGORY_LABELS[item.category] ?? item.category;

                return (
                  <li
                    key={item.id}
                    className="px-5 py-5 transition-colors duration-[var(--duration-fast)] hover:bg-[var(--color-surface-subtle)]/50"
                  >
                    <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
                      <div className="flex min-w-0 items-baseline gap-4">
                        <span className="shrink-0 font-mono text-xs text-[var(--color-ink-muted)]">
                          {String(idx + 1).padStart(2, '0')}
                        </span>

                        <div className="min-w-0 space-y-1.5">
                          <div className="flex flex-wrap items-center gap-2">
                            <h3 className="text-base font-medium tracking-[-0.01em] text-[var(--color-ink)]">
                              {item.title}
                            </h3>
                            <Badge variant="accent">{categoryLabel}</Badge>
                            <Badge variant={item.visibility === 'public' ? 'success' : 'neutral'}>
                              {item.visibility}
                            </Badge>
                          </div>

                          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 font-mono text-[11px] text-[var(--color-ink-muted)]">
                            <span>{formatAchievementDate(item.date)}</span>
                            {item.organization && (
                              <>
                                <span aria-hidden="true">/</span>
                                <span className="text-[var(--color-ink-secondary)]">
                                  {item.organization}
                                </span>
                              </>
                            )}
                            <span aria-hidden="true">/</span>
                            <span>
                              {fileCount === 0
                                ? 'NO FILES'
                                : `${fileCount} ${fileCount === 1 ? 'FILE' : 'FILES'}`}
                            </span>
                            <span aria-hidden="true">/</span>
                            <span>#{String(item.id).padStart(4, '0')}</span>
                          </div>

                          {item.description && (
                            <p className="max-w-3xl pt-0.5 text-sm leading-relaxed text-[var(--color-ink-secondary)]">
                              {item.description}
                            </p>
                          )}
                        </div>
                      </div>

                      {/* Row Actions */}
                      <div className="flex shrink-0 items-center gap-2 pl-8 sm:pl-0">
                        <Button
                          type="button"
                          variant="secondary"
                          size="sm"
                          roll={false}
                          onClick={() => handleOpenEdit(item)}
                        >
                          Edit
                        </Button>
                        <Button
                          type="button"
                          variant="danger"
                          size="sm"
                          roll={false}
                          onClick={() => {
                            setStatusMessage(null);
                            setDeletingAchievement(item);
                          }}
                        >
                          Delete
                        </Button>
                      </div>
                    </div>
                  </li>
                );
              })}
            </ul>
          </Card>
        </motion.div>
      )}

      {/* Create / Edit Achievement Modal */}
      <AchievementFormModal
        isOpen={isFormOpen}
        achievement={editingAchievement}
        onClose={handleCloseForm}
        onSubmit={handleFormSubmit}
      />

      {/* Delete Confirmation Modal */}
      <DeleteAchievementModal
        achievement={deletingAchievement}
        onClose={() => setDeletingAchievement(null)}
        onConfirm={handleConfirmDelete}
      />
    </div>
  );
}
