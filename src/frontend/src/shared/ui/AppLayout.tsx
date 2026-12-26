import { useState, type ReactNode } from 'react';
import { Link, NavLink, useLocation, useNavigate } from 'react-router-dom';
import { AnimatePresence, motion } from 'framer-motion';
import { useAuth } from '../../features/auth/context/AuthContext';
import { AccessibilityToggle } from './AccessibilityToggle';
import { Badge } from './Badge';
import { Button } from './Button';

export interface NavItem {
  index: string;
  label: string;
  to: string;
}

export const PLATFORM_NAV_ITEMS: NavItem[] = [
  { index: '01', label: 'Dashboard', to: '/dashboard' },
  { index: '02', label: 'My Portfolio', to: '/portfolio' },
  { index: '03', label: 'Add Achievement', to: '/achievements/new' },
  { index: '04', label: 'Analytics', to: '/analytics' },
  { index: '05', label: 'Profile', to: '/profile' },
  { index: '06', label: 'Privacy / Settings', to: '/settings' },
];

const EDITORIAL_EASE: [number, number, number, number] = [0.22, 1, 0.36, 1];

export interface AppLayoutProps {
  children: ReactNode;
}

export function AppLayout({ children }: AppLayoutProps) {
  const { user, logout } = useAuth();
  const location = useLocation();
  const navigate = useNavigate();
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const currentNav =
    PLATFORM_NAV_ITEMS.find((item) => location.pathname.startsWith(item.to)) ||
    PLATFORM_NAV_ITEMS[0];

  const todayFormatted = new Intl.DateTimeFormat('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
    .format(new Date())
    .toUpperCase();

  function handleLogout() {
    logout();
    navigate('/login', { replace: true });
  }

  function renderNavList(onNavigate?: () => void) {
    return (
      <nav aria-label="Primary" className="flex-1 px-3 py-5">
        <p className="font-mono-meta mb-3 px-2.5 text-[var(--color-ink-muted)]">Index</p>
        <ul className="space-y-0.5">
          {PLATFORM_NAV_ITEMS.map((item) => {
            const isActive = location.pathname === item.to;
            return (
              <li key={item.to}>
                <NavLink
                  to={item.to}
                  onClick={onNavigate}
                  className={[
                    'relative flex items-center justify-between px-2.5 py-2 text-sm rounded-[var(--radius-xs)]',
                    'transition-colors duration-[var(--duration-fast)]',
                    isActive
                      ? 'bg-[var(--color-surface-subtle)] text-[var(--color-ink)] font-medium'
                      : 'text-[var(--color-ink-secondary)] hover:bg-[var(--color-surface-subtle)] hover:text-[var(--color-ink)]',
                  ].join(' ')}
                >
                  {isActive && (
                    <motion.span
                      layoutId="active-nav-indicator"
                      className="absolute inset-y-1 left-0 w-[2px] bg-[var(--color-accent)]"
                      transition={{ duration: 0.25, ease: EDITORIAL_EASE }}
                    />
                  )}
                  <span className="flex items-center gap-3 pl-1">
                    <span className="font-mono text-[11px] text-[var(--color-ink-muted)]">
                      {item.index}
                    </span>
                    <span>{item.label}</span>
                  </span>
                  {isActive && (
                    <span
                      aria-hidden="true"
                      className="h-1.5 w-1.5 rounded-full bg-[var(--color-accent)]"
                    />
                  )}
                </NavLink>
              </li>
            );
          })}
        </ul>
      </nav>
    );
  }

  return (
    <div className="min-h-screen bg-[var(--color-bg)] text-[var(--color-ink)] lg:flex">
      {/* Desktop Sidebar */}
      <aside className="hidden lg:flex lg:w-[var(--sidebar-width)] lg:shrink-0 lg:flex-col lg:border-r lg:border-[var(--color-border)] lg:bg-[var(--color-surface)] lg:sticky lg:top-0 lg:h-screen">
        <div className="border-b border-[var(--color-border)] px-5 py-5">
          <Link to="/" className="group block focus-visible:outline-none">
            <p className="font-mono-meta text-[var(--color-accent)]">Academic Registry</p>
            <p className="font-editorial mt-1 text-2xl leading-none text-[var(--color-ink)] transition-colors duration-[var(--duration-fast)] group-hover:text-[var(--color-accent)]">
              Student E-Portfolio
            </p>
          </Link>
        </div>

        {renderNavList()}

        <div className="border-t border-[var(--color-border)] p-4">
          <div className="mb-3 space-y-1">
            <div className="flex items-center justify-between gap-2">
              <p className="truncate text-sm font-medium text-[var(--color-ink)]">
                {user?.full_name}
              </p>
              {user?.role && <Badge variant="accent">{user.role}</Badge>}
            </div>
            <p className="truncate font-mono text-[11px] text-[var(--color-ink-muted)]">
              {user?.email}
            </p>
          </div>
          <Button variant="secondary" size="sm" fullWidth onClick={handleLogout}>
            Logout
          </Button>
        </div>
      </aside>

      {/* Mobile Drawer */}
      <AnimatePresence>
        {mobileMenuOpen && (
          <div className="fixed inset-0 z-40 lg:hidden">
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.2 }}
              onClick={() => setMobileMenuOpen(false)}
              className="fixed inset-0 bg-black/25"
            />
            <motion.aside
              initial={{ x: '-100%' }}
              animate={{ x: 0 }}
              exit={{ x: '-100%' }}
              transition={{ duration: 0.28, ease: EDITORIAL_EASE }}
              className="relative z-50 flex h-full w-72 flex-col border-r border-[var(--color-border)] bg-[var(--color-surface)]"
            >
              <div className="flex items-center justify-between border-b border-[var(--color-border)] px-5 py-4">
                <Link
                  to="/"
                  onClick={() => setMobileMenuOpen(false)}
                  className="group block focus-visible:outline-none"
                >
                  <p className="font-mono-meta text-[var(--color-accent)]">Academic Registry</p>
                  <p className="font-editorial mt-0.5 text-xl leading-none text-[var(--color-ink)] transition-colors duration-[var(--duration-fast)] group-hover:text-[var(--color-accent)]">
                    Student E-Portfolio
                  </p>
                </Link>
                <button
                  type="button"
                  onClick={() => setMobileMenuOpen(false)}
                  className="font-mono text-xs text-[var(--color-ink-muted)] hover:text-[var(--color-ink)] cursor-pointer px-2 py-1 border border-[var(--color-border)] rounded-[var(--radius-xs)]"
                >
                  ESC
                </button>
              </div>
              {renderNavList(() => setMobileMenuOpen(false))}
              <div className="border-t border-[var(--color-border)] p-4">
                <p className="truncate text-sm font-medium text-[var(--color-ink)]">
                  {user?.full_name}
                </p>
                <p className="mb-3 truncate font-mono text-[11px] text-[var(--color-ink-muted)]">
                  {user?.email}
                </p>
                <Button variant="secondary" size="sm" fullWidth onClick={handleLogout}>
                  Logout
                </Button>
              </div>
            </motion.aside>
          </div>
        )}
      </AnimatePresence>

      {/* Main Content Shell */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex h-[var(--topbar-height)] items-center justify-between border-b border-[var(--color-border)] bg-[var(--color-bg)]/95 px-4 backdrop-blur-xs sm:px-8">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setMobileMenuOpen(true)}
              aria-label="Open navigation menu"
              className="inline-flex h-8 items-center border border-[var(--color-border)] bg-[var(--color-surface)] px-2.5 font-mono text-[11px] uppercase tracking-[0.08em] text-[var(--color-ink)] rounded-[var(--radius-xs)] lg:hidden cursor-pointer"
            >
              Menu
            </button>
            <div className="flex items-center gap-2 font-mono-meta text-[var(--color-ink-muted)]">
              <span>{currentNav.index}</span>
              <span aria-hidden="true">/</span>
              <span className="text-[var(--color-ink)]">{currentNav.label}</span>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <AccessibilityToggle />
            <span className="hidden md:inline font-mono text-[11px] tracking-[0.06em] text-[var(--color-ink-muted)]">
              {todayFormatted}
            </span>
            <button
              type="button"
              onClick={handleLogout}
              className="font-mono-meta text-[var(--color-ink-secondary)] hover:text-[var(--color-ink)] transition-colors cursor-pointer lg:hidden"
            >
              Logout
            </button>
          </div>
        </header>

        <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-8 sm:px-8 sm:py-10">
          <motion.div
            key={location.pathname}
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.34, ease: EDITORIAL_EASE }}
          >
            {children}
          </motion.div>
        </main>
      </div>
    </div>
  );
}
