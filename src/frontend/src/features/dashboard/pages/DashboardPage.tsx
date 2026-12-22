import { useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useAuth } from '../../auth';
import { Badge, Button, Card } from '../../../shared/ui';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

interface QuickModule {
  index: string;
  label: string;
  description: string;
  ticket: string;
  to: string;
}

const WORKSPACE_MODULES: QuickModule[] = [
  {
    index: '02',
    label: 'My Portfolio',
    description: 'Browse, filter, and organize your academic and extracurricular achievements.',
    ticket: 'DIP-16',
    to: '/portfolio',
  },
  {
    index: '03',
    label: 'Add Achievement',
    description: 'Record a new accomplishment and attach supporting PDF or image certificates.',
    ticket: 'DIP-16 / DIP-17',
    to: '/achievements/new',
  },
  {
    index: '04',
    label: 'Analytics',
    description: 'Review descriptive progress charts grouped by category and month.',
    ticket: 'DIP-19',
    to: '/analytics',
  },
  {
    index: '05',
    label: 'Profile',
    description: 'Maintain university, major, course year, biography, and avatar details.',
    ticket: 'DIP-15',
    to: '/profile',
  },
  {
    index: '06',
    label: 'Privacy / Settings',
    description: 'Control public or private portfolio visibility, email display, and analytics.',
    ticket: 'DIP-18',
    to: '/settings',
  },
];

export function DashboardPage() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const memberSince = user?.created_at
    ? new Intl.DateTimeFormat('en-GB', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
      })
        .format(new Date(user.created_at))
        .toUpperCase()
    : '—';

  function handleLogout() {
    logout();
    navigate('/login', { replace: true });
  }

  return (
    <div className="space-y-10">
      {/* Editorial Masthead */}
      <header className="flex flex-col justify-between gap-6 border-b border-[var(--color-border)] pb-8 sm:flex-row sm:items-end">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="font-mono-meta text-[var(--color-ink-muted)]">
              Section 01 // Overview
            </span>
            <Badge variant="success">Authenticated</Badge>
          </div>
          <h1 className="font-editorial mt-3 text-4xl leading-[1.05] text-[var(--color-ink)] sm:text-5xl">
            Welcome, <span className="italic">{user?.full_name}</span>
          </h1>
          <p className="mt-2.5 max-w-xl text-sm leading-relaxed text-[var(--color-ink-secondary)]">
            Your centralized student e-portfolio workspace for verified achievements, supporting
            evidence, and descriptive academic analytics.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <Button
            variant="primary"
            size="md"
            trailingArrow
            onClick={() => navigate('/achievements/new')}
          >
            Add Achievement
          </Button>
          <Button variant="secondary" size="md" onClick={handleLogout}>
            Logout
          </Button>
        </div>
      </header>

      {/* Architectural Metric Strip (01) */}
      <motion.section
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.36, delay: 0.05, ease: EDITORIAL_EASE }}
        aria-label="Summary metrics"
        className="grid grid-cols-1 divide-y divide-[var(--color-border)] border border-[var(--color-border)] bg-[var(--color-surface)] rounded-[var(--radius-sm)] sm:grid-cols-3 sm:divide-x sm:divide-y-0"
      >
        <div className="p-5">
          <div className="flex items-center justify-between">
            <span className="font-mono-meta text-[var(--color-ink-muted)]">01 / Achievements</span>
            <Badge variant="neutral">DIP-16</Badge>
          </div>
          <p className="font-editorial mt-4 text-4xl leading-none text-[var(--color-ink)]">00</p>
          <p className="mt-2 text-xs text-[var(--color-ink-secondary)]">
            Stored records in PostgreSQL
          </p>
        </div>

        <div className="p-5">
          <div className="flex items-center justify-between">
            <span className="font-mono-meta text-[var(--color-ink-muted)]">02 / Evidence</span>
            <Badge variant="neutral">DIP-17</Badge>
          </div>
          <p className="font-editorial mt-4 text-4xl leading-none text-[var(--color-ink)]">00</p>
          <p className="mt-2 text-xs text-[var(--color-ink-secondary)]">
            Certificates archived in MinIO S3
          </p>
        </div>

        <div className="p-5">
          <div className="flex items-center justify-between">
            <span className="font-mono-meta text-[var(--color-ink-muted)]">03 / Visibility</span>
            <Badge variant="accent">Private</Badge>
          </div>
          <p className="font-editorial mt-4 text-4xl leading-none text-[var(--color-ink)]">
            Active
          </p>
          <p className="mt-2 text-xs text-[var(--color-ink-secondary)]">
            Session verified via GET /api/auth/me
          </p>
        </div>
      </motion.section>

      {/* Account Dossier (02) */}
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.36, delay: 0.1, ease: EDITORIAL_EASE }}
      >
        <Card
          index="01"
          title="Account Record"
          subtitle="GET /api/auth/me"
          action={<Badge variant="accent">{user?.role}</Badge>}
          padded={false}
        >
          <dl className="grid grid-cols-1 divide-y divide-[var(--color-border)] sm:grid-cols-2 sm:divide-y-0">
            <div className="border-b border-[var(--color-border)] px-5 py-4 sm:border-r">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">Full Name</dt>
              <dd className="mt-1.5 text-sm font-medium text-[var(--color-ink)]">
                {user?.full_name}
              </dd>
            </div>

            <div className="border-b border-[var(--color-border)] px-5 py-4">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">Email Address</dt>
              <dd className="mt-1.5 font-mono text-xs text-[var(--color-ink)]">{user?.email}</dd>
            </div>

            <div className="border-b border-[var(--color-border)] px-5 py-4 sm:border-b-0 sm:border-r">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">Registry ID</dt>
              <dd className="mt-1.5 font-mono text-xs text-[var(--color-ink)]">
                #{String(user?.id ?? 0).padStart(4, '0')}
              </dd>
            </div>

            <div className="px-5 py-4">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">Registered On</dt>
              <dd className="mt-1.5 font-mono text-xs text-[var(--color-ink)]">{memberSince}</dd>
            </div>
          </dl>
        </Card>
      </motion.div>

      {/* Platform Index Directory (03) */}
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.36, delay: 0.15, ease: EDITORIAL_EASE }}
      >
        <Card
          index="02"
          title="Platform Directory"
          subtitle="MVP Modules // API_CONTRACT.md"
          padded={false}
        >
          <ul className="divide-y divide-[var(--color-border)]">
            {WORKSPACE_MODULES.map((mod) => (
              <li key={mod.to}>
                <button
                  type="button"
                  onClick={() => navigate(mod.to)}
                  className="group flex w-full items-center justify-between gap-4 px-5 py-4 text-left transition-colors duration-[var(--duration-fast)] hover:bg-[var(--color-surface-subtle)] cursor-pointer"
                >
                  <div className="flex min-w-0 items-baseline gap-4">
                    <span className="font-mono text-xs text-[var(--color-ink-muted)]">
                      {mod.index}
                    </span>
                    <div className="min-w-0">
                      <p className="text-sm font-medium text-[var(--color-ink)]">{mod.label}</p>
                      <p className="mt-0.5 text-xs text-[var(--color-ink-secondary)]">
                        {mod.description}
                      </p>
                    </div>
                  </div>
                  <div className="flex shrink-0 items-center gap-3">
                    <Badge variant="neutral" className="hidden sm:inline-flex">
                      {mod.ticket}
                    </Badge>
                    <span
                      aria-hidden="true"
                      className="font-mono text-xs text-[var(--color-ink-muted)] transition-transform duration-[var(--duration-fast)] group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-[var(--color-ink)]"
                    >
                      ↗
                    </span>
                  </div>
                </button>
              </li>
            ))}
          </ul>
        </Card>
      </motion.div>
    </div>
  );
}
