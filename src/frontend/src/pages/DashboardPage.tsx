import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

export function DashboardPage() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  function handleLogout() {
    logout();
    navigate('/login', { replace: true });
  }

  const formattedDate = user?.created_at
    ? new Date(user.created_at).toLocaleDateString(undefined, {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
      })
    : '—';

  return (
    <div className="min-h-screen bg-slate-50">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-4 sm:px-6">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-indigo-600 text-sm font-semibold text-white">
              EP
            </div>
            <div>
              <span className="block text-sm font-semibold text-slate-900">
                Student E-Portfolio
              </span>
              <span className="block text-xs text-slate-500">Achievement Analytics</span>
            </div>
          </div>

          <button
            type="button"
            onClick={handleLogout}
            className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 shadow-xs transition hover:bg-slate-50 hover:text-slate-900 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2"
          >
            Logout
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-4 py-8 sm:px-6">
        <div className="mb-8">
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Welcome back, {user?.full_name}
          </h1>
          <p className="mt-1 text-sm text-slate-600">
            Your authenticated Student E-Portfolio workspace is ready.
          </p>
        </div>

        <section className="rounded-2xl bg-white p-6 shadow-xs ring-1 ring-slate-200">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-100 pb-4">
            <div>
              <h2 className="text-base font-semibold text-slate-900">Account Information</h2>
              <p className="text-xs text-slate-500">Loaded from GET /api/auth/me</p>
            </div>
            <span className="inline-flex items-center rounded-full bg-indigo-50 px-3 py-1 text-xs font-semibold capitalize text-indigo-700 ring-1 ring-inset ring-indigo-600/20">
              {user?.role}
            </span>
          </div>

          <dl className="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="rounded-xl bg-slate-50 p-4">
              <dt className="text-xs font-medium uppercase tracking-wider text-slate-500">
                Full Name
              </dt>
              <dd className="mt-1 text-sm font-semibold text-slate-900">{user?.full_name}</dd>
            </div>

            <div className="rounded-xl bg-slate-50 p-4">
              <dt className="text-xs font-medium uppercase tracking-wider text-slate-500">
                Email Address
              </dt>
              <dd className="mt-1 text-sm font-semibold text-slate-900">{user?.email}</dd>
            </div>

            <div className="rounded-xl bg-slate-50 p-4">
              <dt className="text-xs font-medium uppercase tracking-wider text-slate-500">
                User ID
              </dt>
              <dd className="mt-1 text-sm font-semibold text-slate-900">#{user?.id}</dd>
            </div>

            <div className="rounded-xl bg-slate-50 p-4">
              <dt className="text-xs font-medium uppercase tracking-wider text-slate-500">
                Member Since
              </dt>
              <dd className="mt-1 text-sm font-semibold text-slate-900">{formattedDate}</dd>
            </div>
          </dl>
        </section>

        <section className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div className="rounded-2xl bg-white p-5 shadow-xs ring-1 ring-slate-200">
            <p className="text-xs font-medium uppercase tracking-wider text-slate-500">
              Achievements
            </p>
            <p className="mt-2 text-2xl font-bold text-slate-900">0</p>
            <p className="mt-1 text-xs text-slate-500">Achievement CRUD coming in next sprint</p>
          </div>

          <div className="rounded-2xl bg-white p-5 shadow-xs ring-1 ring-slate-200">
            <p className="text-xs font-medium uppercase tracking-wider text-slate-500">
              Certificates
            </p>
            <p className="mt-2 text-2xl font-bold text-slate-900">0</p>
            <p className="mt-1 text-xs text-slate-500">MinIO S3 uploads coming in next sprint</p>
          </div>

          <div className="rounded-2xl bg-white p-5 shadow-xs ring-1 ring-slate-200">
            <p className="text-xs font-medium uppercase tracking-wider text-slate-500">
              Analytics
            </p>
            <p className="mt-2 text-2xl font-bold text-slate-900">Ready</p>
            <p className="mt-1 text-xs text-slate-500">Connected to Go + PostgreSQL backend</p>
          </div>
        </section>
      </main>
    </div>
  );
}
