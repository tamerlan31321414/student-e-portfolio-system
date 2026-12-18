import type { ReactNode } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

export function ProtectedRoute({ children }: { children: ReactNode }) {
  const { user, isLoading } = useAuth();
  const location = useLocation();

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-[var(--color-bg)]">
        <div className="flex flex-col items-center gap-3 border border-[var(--color-border)] bg-[var(--color-surface)] px-8 py-6 rounded-[var(--radius-sm)]">
          <span className="h-4 w-4 animate-spin rounded-full border border-[var(--color-border-strong)] border-t-transparent" />
          <p className="font-mono-meta text-[var(--color-ink-muted)]">Verifying session</p>
        </div>
      </div>
    );
  }

  if (!user) {
    return <Navigate to="/login" state={{ from: location }} replace />;
  }

  return <>{children}</>;
}
