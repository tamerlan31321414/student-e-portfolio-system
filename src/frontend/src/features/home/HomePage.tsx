import { Link, useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useAuth } from '../auth';
import { AccessibilityToggle, Badge, Button } from '../../shared/ui';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

interface CapabilityItem {
  index: string;
  title: string;
  subtitle: string;
  description: string;
  meta: string;
}

const CAPABILITIES: CapabilityItem[] = [
  {
    index: '01',
    title: 'Portfolio',
    subtitle: 'Structured Achievement Registry',
    description:
      'Catalog academic honors, competitions, research publications, certifications, and projects in one searchable ledger with clear chronology and category taxonomy.',
    meta: 'CRUD / FILTERING / CATEGORIES',
  },
  {
    index: '02',
    title: 'Files',
    subtitle: 'Verified Supporting Evidence',
    description:
      'Attach PDF diplomas, award certificates, and visual documentation directly to each achievement record with secure S3-compatible object storage.',
    meta: 'PDF / PNG / JPEG / WEBP — UP TO 10 MB',
  },
  {
    index: '03',
    title: 'Analytics',
    subtitle: 'Descriptive Progress Overview',
    description:
      'Track total accomplishments, distribution across academic categories, and monthly activity dynamics to prepare objective reports for supervisors and applications.',
    meta: 'BY CATEGORY / BY MONTH / RECENT MILESTONES',
  },
  {
    index: '04',
    title: 'Privacy & Data Control',
    subtitle: 'Student-Owned Visibility',
    description:
      'Decide precisely what remains private and what can be shared. Manage global portfolio visibility, contact email exposure, and analytics display from one panel.',
    meta: 'PUBLIC OR PRIVATE / GRANULAR CONTROLS',
  },
];

export function HomePage() {
  const { user, isLoading, logout } = useAuth();
  const navigate = useNavigate();

  function handleLogout() {
    logout();
    navigate('/', { replace: true });
  }

  return (
    <div className="min-h-screen flex flex-col bg-[var(--color-bg)] text-[var(--color-ink)]">
      {/* Top Navigation Bar */}
      <header className="sticky top-0 z-30 border-b border-[var(--color-border)] bg-[var(--color-surface)]/95 backdrop-blur-xs">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-8">
          <Link to="/" className="group flex items-baseline gap-3 focus-visible:outline-none">
            <span className="inline-flex h-7 w-7 items-center justify-center border border-[var(--color-accent)] bg-[var(--color-accent)] font-mono text-[11px] font-medium text-[var(--color-ink-inverse)] rounded-[var(--radius-xs)] transition-colors duration-[var(--duration-fast)] group-hover:border-[var(--color-accent-hover)] group-hover:bg-[var(--color-accent-hover)]">
              EP
            </span>
            <div className="flex flex-col">
              <span className="font-editorial text-2xl leading-none text-[var(--color-ink)]">
                Student E-Portfolio
              </span>
              <span className="hidden font-mono text-[10px] uppercase tracking-[0.1em] text-[var(--color-ink-muted)] sm:block">
                Academic Achievement System
              </span>
            </div>
          </Link>

          <nav aria-label="Header navigation" className="flex items-center gap-2 sm:gap-3">
            <AccessibilityToggle />
            {isLoading ? (
              <span className="font-mono-meta text-[var(--color-ink-muted)]">Checking...</span>
            ) : user ? (
              <>
                <Link
                  to="/profile"
                  className="hidden items-center gap-2 border border-[var(--color-border)] bg-[var(--color-bg)] px-3 py-1.5 rounded-[var(--radius-xs)] transition-colors duration-[var(--duration-fast)] hover:border-[var(--color-border-strong)] md:inline-flex"
                >
                  <span className="text-xs font-medium text-[var(--color-ink)]">
                    {user.full_name}
                  </span>
                  <Badge variant="accent">{user.role}</Badge>
                </Link>
                <Button
                  variant="primary"
                  size="sm"
                  trailingArrow
                  onClick={() => navigate('/dashboard')}
                >
                  Dashboard
                </Button>
                <Button variant="secondary" size="sm" onClick={handleLogout}>
                  Logout
                </Button>
              </>
            ) : (
              <>
                <Button variant="secondary" size="sm" onClick={() => navigate('/login')}>
                  Sign in
                </Button>
                <Button
                  variant="primary"
                  size="sm"
                  trailingArrow
                  onClick={() => navigate('/register')}
                >
                  Create account
                </Button>
              </>
            )}
          </nav>
        </div>
      </header>

      <main className="flex-1">
        {/* Hero Section */}
        <section className="border-b border-[var(--color-border)] bg-[var(--color-surface)]">
          <div className="mx-auto max-w-6xl px-4 py-16 sm:px-8 sm:py-24">
            <div className="grid grid-cols-1 gap-12 lg:grid-cols-12 lg:items-end">
              <motion.div
                initial={{ opacity: 0, y: 12 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.42, ease: EDITORIAL_EASE }}
                className="lg:col-span-8"
              >
                <div className="flex flex-wrap items-center gap-2.5">
                  <span className="font-mono-meta text-[var(--color-accent)]">
                    00 // Academic Registry
                  </span>
                  <Badge variant="neutral">University Platform</Badge>
                </div>

                <h1 className="font-editorial mt-5 text-5xl leading-[1.02] text-[var(--color-ink)] sm:text-6xl lg:text-[4.25rem]">
                  One structured archive for every{' '}
                  <span className="italic text-[var(--color-accent)]">academic</span> achievement.
                </h1>

                <p className="mt-6 max-w-2xl text-base leading-relaxed text-[var(--color-ink-secondary)]">
                  Student E-Portfolio replaces scattered folders, spreadsheets, and cloud links
                  with a centralized digital record. Document coursework, competitions, and
                  certifications, attach verified evidence, and review your progress through clear
                  descriptive analytics.
                </p>

                <div className="mt-8 flex flex-wrap items-center gap-3">
                  {user ? (
                    <>
                      <Button
                        variant="primary"
                        size="lg"
                        trailingArrow
                        onClick={() => navigate('/dashboard')}
                      >
                        Open Dashboard
                      </Button>
                      <Button
                        variant="secondary"
                        size="lg"
                        onClick={() => navigate('/portfolio')}
                      >
                        View My Portfolio
                      </Button>
                    </>
                  ) : (
                    <>
                      <Button
                        variant="primary"
                        size="lg"
                        trailingArrow
                        onClick={() => navigate('/register')}
                      >
                        Create account
                      </Button>
                      <Button variant="secondary" size="lg" onClick={() => navigate('/login')}>
                        Sign in
                      </Button>
                    </>
                  )}
                </div>
              </motion.div>

              {/* Editorial Summary Ledger */}
              <motion.aside
                initial={{ opacity: 0, y: 14 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.44, delay: 0.08, ease: EDITORIAL_EASE }}
                className="lg:col-span-4"
              >
                <div className="border border-[var(--color-border)] bg-[var(--color-bg)] rounded-[var(--radius-sm)]">
                  <div className="flex items-center justify-between border-b border-[var(--color-border)] px-4 py-3">
                    <span className="font-mono-meta text-[var(--color-ink-muted)]">
                      System Overview
                    </span>
                    <Badge variant="accent">MVP 1.0</Badge>
                  </div>
                  <dl className="divide-y divide-[var(--color-border)] px-4">
                    <div className="flex items-baseline justify-between py-3">
                      <dt className="font-mono-meta text-[var(--color-ink-muted)]">Audience</dt>
                      <dd className="text-xs font-medium text-[var(--color-ink)]">
                        Students &amp; Supervisors
                      </dd>
                    </div>
                    <div className="flex items-baseline justify-between py-3">
                      <dt className="font-mono-meta text-[var(--color-ink-muted)]">Core Modules</dt>
                      <dd className="font-mono text-xs text-[var(--color-ink)]">04 Pillars</dd>
                    </div>
                    <div className="flex items-baseline justify-between py-3">
                      <dt className="font-mono-meta text-[var(--color-ink-muted)]">Ownership</dt>
                      <dd className="text-xs font-medium text-[var(--color-ink)]">
                        Student-Controlled
                      </dd>
                    </div>
                    <div className="flex items-baseline justify-between py-3">
                      <dt className="font-mono-meta text-[var(--color-ink-muted)]">Evidence</dt>
                      <dd className="font-mono text-xs text-[var(--color-ink)]">
                        PDF / Image Archive
                      </dd>
                    </div>
                  </dl>
                </div>
              </motion.aside>
            </div>
          </div>
        </section>

        {/* 01–04 Capabilities Section */}
        <section className="mx-auto max-w-6xl px-4 py-16 sm:px-8 sm:py-20">
          <div className="mb-10 flex flex-col justify-between gap-4 border-b border-[var(--color-border)] pb-6 sm:flex-row sm:items-end">
            <div>
              <span className="font-mono-meta text-[var(--color-accent)]">
                Platform Architecture
              </span>
              <h2 className="font-editorial mt-2 text-4xl leading-none text-[var(--color-ink)] sm:text-5xl">
                Core Capabilities
              </h2>
            </div>
            <p className="max-w-md text-sm text-[var(--color-ink-secondary)]">
              Four focused modules built around academic evidence, clear categorization, and
              explicit privacy boundaries.
            </p>
          </div>

          <div className="grid grid-cols-1 border-t border-l border-[var(--color-border)] bg-[var(--color-surface)] md:grid-cols-2">
            {CAPABILITIES.map((item, idx) => (
              <motion.article
                key={item.index}
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.36, delay: 0.06 * idx, ease: EDITORIAL_EASE }}
                className="flex flex-col justify-between border-r border-b border-[var(--color-border)] p-6 sm:p-8"
              >
                <div>
                  <div className="flex items-center justify-between gap-3">
                    <span className="font-mono text-xs font-medium text-[var(--color-accent)]">
                      {item.index}
                    </span>
                    <span className="font-mono text-[11px] text-[var(--color-ink-muted)]">
                      {item.subtitle}
                    </span>
                  </div>
                  <h3 className="font-editorial mt-4 text-3xl leading-none text-[var(--color-ink)]">
                    {item.title}
                  </h3>
                  <p className="mt-3 text-sm leading-relaxed text-[var(--color-ink-secondary)]">
                    {item.description}
                  </p>
                </div>

                <div className="mt-6 border-t border-[var(--color-border)] pt-4">
                  <span className="font-mono-meta text-[var(--color-ink-muted)]">{item.meta}</span>
                </div>
              </motion.article>
            ))}
          </div>
        </section>
      </main>

      {/* Editorial Footer */}
      <footer className="border-t border-[var(--color-border)] bg-[var(--color-surface)]">
        <div className="mx-auto flex max-w-6xl flex-col justify-between gap-6 px-4 py-8 sm:flex-row sm:items-center sm:px-8">
          <div className="space-y-1">
            <Link
              to="/"
              className="font-editorial text-xl leading-none text-[var(--color-ink)] hover:text-[var(--color-accent)] transition-colors"
            >
              Student E-Portfolio
            </Link>
            <p className="font-mono text-[11px] text-[var(--color-ink-muted)]">
              ASTANA IT UNIVERSITY // DIPLOMA PROJECT
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-5 font-mono-meta text-[var(--color-ink-muted)]">
            {user ? (
              <>
                <Link to="/dashboard" className="hover:text-[var(--color-ink)] transition-colors">
                  Dashboard
                </Link>
                <Link to="/portfolio" className="hover:text-[var(--color-ink)] transition-colors">
                  Portfolio
                </Link>
                <Link to="/analytics" className="hover:text-[var(--color-ink)] transition-colors">
                  Analytics
                </Link>
                <Link to="/settings" className="hover:text-[var(--color-ink)] transition-colors">
                  Privacy
                </Link>
              </>
            ) : (
              <>
                <Link to="/login" className="hover:text-[var(--color-ink)] transition-colors">
                  Sign in
                </Link>
                <Link to="/register" className="hover:text-[var(--color-ink)] transition-colors">
                  Create account
                </Link>
              </>
            )}
          </div>
        </div>
      </footer>
    </div>
  );
}
