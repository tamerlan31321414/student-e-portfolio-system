import { useState, type FormEvent } from 'react';
import { Link, Navigate, useNavigate } from 'react-router-dom';
import { ApiError } from '../../../shared/api/client';
import { Button, Input } from '../../../shared/ui';
import { AuthShell } from '../components/AuthShell';
import { useAuth } from '../context/AuthContext';

export function LoginPage() {
  const { user, login } = useAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  if (user) {
    return <Navigate to="/dashboard" replace />;
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setSubmitting(true);

    try {
      await login({ email: email.trim(), password });
      navigate('/dashboard', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Unable to reach the server. Please verify the backend API is running.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthShell
      index="01 / Access"
      heading="Sign in"
      subheading="Enter your institutional credentials to access your e-portfolio."
      footer={
        <p className="text-xs text-[var(--color-ink-secondary)]">
          New to the platform?{' '}
          <Link
            to="/register"
            className="font-medium text-[var(--color-accent)] underline underline-offset-4 hover:text-[var(--color-ink)]"
          >
            Create an account
          </Link>
        </p>
      }
    >
      {error && (
        <div
          role="alert"
          className="mb-5 border border-[var(--color-danger-border)] bg-[var(--color-danger-bg)] px-3.5 py-2.5 text-xs text-[var(--color-danger)] rounded-[var(--radius-xs)]"
        >
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-4">
        <Input
          id="email"
          label="Email Address"
          type="email"
          required
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="student@aitu.edu.kz"
        />

        <Input
          id="password"
          label="Password"
          type="password"
          required
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder="Enter your password"
        />

        <div className="pt-2">
          <Button
            type="submit"
            variant="primary"
            size="lg"
            fullWidth
            loading={submitting}
            loadingText="Signing in..."
            trailingArrow
          >
            Sign in to Portfolio
          </Button>
        </div>
      </form>
    </AuthShell>
  );
}
