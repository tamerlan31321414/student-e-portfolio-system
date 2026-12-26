import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { motion } from 'framer-motion';
import { AccessibilityToggle } from '../../../shared/ui';

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

interface AuthShellProps {
  index: string;
  heading: string;
  subheading: string;
  children: ReactNode;
  footer: ReactNode;
}

export function AuthShell({ index, heading, subheading, children, footer }: AuthShellProps) {
  return (
    <div className="min-h-screen bg-[var(--color-bg)] text-[var(--color-ink)] lg:grid lg:grid-cols-12">
      {/* Left Archival Editorial Column */}
      <aside className="hidden lg:col-span-5 lg:flex lg:flex-col lg:justify-between lg:border-r lg:border-[var(--color-border)] lg:bg-[var(--color-surface)] lg:p-10">
        <div>
          <Link to="/" className="group inline-block focus-visible:outline-none">
            <p className="font-mono-meta text-[var(--color-accent)]">
              Academic Achievement Platform
            </p>
            <p className="font-editorial mt-2 text-3xl leading-none text-[var(--color-ink)] transition-colors duration-[var(--duration-fast)] group-hover:text-[var(--color-accent)]">
              Student E-Portfolio
            </p>
          </Link>
        </div>

        <motion.div
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.45, ease: EDITORIAL_EASE }}
          className="space-y-6"
        >
          <p className="font-editorial text-4xl leading-[1.1] text-[var(--color-ink)]">
            A structured digital record for academic work, verified certificates, and measurable
            progress.
          </p>

          <dl className="divide-y divide-[var(--color-border)] border-y border-[var(--color-border)]">
            <div className="flex items-baseline justify-between py-3">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">01 / Archive</dt>
              <dd className="text-xs text-[var(--color-ink-secondary)]">
                Academic &amp; extracurricular records
              </dd>
            </div>
            <div className="flex items-baseline justify-between py-3">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">02 / Evidence</dt>
              <dd className="text-xs text-[var(--color-ink-secondary)]">
                Verified certificates &amp; documents
              </dd>
            </div>
            <div className="flex items-baseline justify-between py-3">
              <dt className="font-mono-meta text-[var(--color-ink-muted)]">03 / Analytics</dt>
              <dd className="text-xs text-[var(--color-ink-secondary)]">
                Descriptive progress overview
              </dd>
            </div>
          </dl>
        </motion.div>

        <div className="flex items-center justify-between font-mono text-[11px] text-[var(--color-ink-muted)]">
          <span>VERSION 1.0 // MVP</span>
          <span>ASTANA IT UNIVERSITY</span>
        </div>
      </aside>

      {/* Right Form Column */}
      <main className="relative flex min-h-screen flex-col justify-center px-4 py-12 sm:px-8 lg:col-span-7">
        <div className="absolute top-4 right-4 sm:top-6 sm:right-8">
          <AccessibilityToggle />
        </div>
        <motion.div
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.38, ease: EDITORIAL_EASE }}
          className="mx-auto w-full max-w-md"
        >
          <div className="mb-6 lg:hidden">
            <Link to="/" className="group inline-block focus-visible:outline-none">
              <p className="font-mono-meta text-[var(--color-accent)]">Academic Registry</p>
              <p className="font-editorial mt-1 text-2xl leading-none text-[var(--color-ink)] transition-colors duration-[var(--duration-fast)] group-hover:text-[var(--color-accent)]">
                Student E-Portfolio
              </p>
            </Link>
          </div>

          <div className="border border-[var(--color-border)] bg-[var(--color-surface)] rounded-[var(--radius-sm)]">
            <div className="border-b border-[var(--color-border)] px-6 py-6 sm:px-8">
              <span className="font-mono-meta text-[var(--color-ink-muted)]">{index}</span>
              <h1 className="font-editorial mt-2 text-4xl leading-none text-[var(--color-ink)]">
                {heading}
              </h1>
              <p className="mt-2 text-sm text-[var(--color-ink-secondary)]">{subheading}</p>
            </div>

            <div className="px-6 py-6 sm:px-8">{children}</div>

            <div className="border-t border-[var(--color-border)] bg-[var(--color-bg)]/60 px-6 py-4 sm:px-8">
              {footer}
            </div>
          </div>
        </motion.div>
      </main>
    </div>
  );
}
