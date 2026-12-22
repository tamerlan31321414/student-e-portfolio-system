import { useState, type FormEvent } from 'react';
import { Link, Navigate, useNavigate } from 'react-router-dom';
import { ApiError } from '../../../shared/api/client';
import { Button, Input, Select } from '../../../shared/ui';
import { AuthShell } from '../components/AuthShell';
import { useAuth } from '../context/AuthContext';

export function RegisterPage() {
  const { user, register } = useAuth();
  const navigate = useNavigate();

  const [fullName, setFullName] = useState('');
  const [email, setEmail] = useState('');
  const [role, setRole] = useState<'student' | 'supervisor'>('student');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  if (user) {
    return <Navigate to="/dashboard" replace />;
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);

    if (fullName.trim().length < 2) {
      setError('Full name must contain at least 2 characters.');
      return;
    }
    if (password.length < 6) {
      setError('Password must be at least 6 characters long.');
      return;
    }
    if (password !== confirmPassword) {
      setError('Passwords do not match.');
      return;
    }

    setSubmitting(true);
    try {
      await register({
        full_name: fullName.trim(),
        email: email.trim(),
        password,
        role,
      });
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
      index="02 / Registration"
      heading="Create account"
      subheading="Register your academic profile to start archiving achievements."
      footer={
        <p className="text-xs text-[var(--color-ink-secondary)]">
          Already registered?{' '}
          <Link
            to="/login"
            className="font-medium text-[var(--color-accent)] underline underline-offset-4 hover:text-[var(--color-ink)]"
          >
            Sign in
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
          id="fullName"
          label="Full Name"
          hint="MIN 2 CHARS"
          type="text"
          required
          minLength={2}
          autoComplete="name"
          value={fullName}
          onChange={(e) => setFullName(e.target.value)}
          placeholder="Murat Tamerlan"
        />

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

        <Select
          id="role"
          label="Academic Role"
          value={role}
          onChange={(e) => setRole(e.target.value as 'student' | 'supervisor')}
        >
          <option value="student">Student</option>
          <option value="supervisor">Academic Supervisor</option>
        </Select>

        <Input
          id="password"
          label="Password"
          hint="MIN 6 CHARS"
          type="password"
          required
          minLength={6}
          autoComplete="new-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder="Create a password"
        />

        <Input
          id="confirmPassword"
          label="Confirm Password"
          type="password"
          required
          minLength={6}
          autoComplete="new-password"
          value={confirmPassword}
          onChange={(e) => setConfirmPassword(e.target.value)}
          placeholder="Repeat your password"
        />

        <div className="pt-2">
          <Button
            type="submit"
            variant="primary"
            size="lg"
            fullWidth
            loading={submitting}
            loadingText="Creating account..."
            trailingArrow
          >
            Register Account
          </Button>
        </div>
      </form>
    </AuthShell>
  );
}
