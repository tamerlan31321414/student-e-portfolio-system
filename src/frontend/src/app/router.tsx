import { Navigate, Outlet, Route, Routes } from 'react-router-dom';
import { LoginPage, ProtectedRoute, RegisterPage } from '../features/auth';
import { DashboardPage } from '../features/dashboard';
import { HomePage } from '../features/home';
import { AppLayout, PlaceholderPage } from '../shared/ui';

function ProtectedShell() {
  return (
    <ProtectedRoute>
      <AppLayout>
        <Outlet />
      </AppLayout>
    </ProtectedRoute>
  );
}

export function AppRouter() {
  return (
    <Routes>
      {/* Public Routes */}
      <Route path="/" element={<HomePage />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />

      {/* Protected Platform Routes */}
      <Route element={<ProtectedShell />}>
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route
          path="/portfolio"
          element={
            <PlaceholderPage
              index="02"
              ticket="DIP-16"
              title="My Portfolio"
              description="Filterable ledger of your academic, research, competition, and extracurricular achievements with attached certificates."
              endpoints={[
                'GET /api/achievements?category=&visibility=&search=',
                'GET /api/achievements/:id',
                'PUT /api/achievements/:id',
                'DELETE /api/achievements/:id',
              ]}
              plannedFields={[
                'id',
                'title',
                'category',
                'description',
                'date',
                'organization',
                'visibility',
                'files',
              ]}
            />
          }
        />
        <Route
          path="/achievements/new"
          element={
            <PlaceholderPage
              index="03"
              ticket="DIP-16 / DIP-17"
              title="Add Achievement"
              description="Structured form to publish a new achievement record and attach PDF or image supporting evidence stored in MinIO."
              endpoints={[
                'POST /api/achievements',
                'POST /api/achievements/:id/files (multipart/form-data)',
                'GET /api/files/:id',
                'DELETE /api/files/:id',
              ]}
              plannedFields={[
                'title',
                'category',
                'description',
                'date',
                'organization',
                'visibility',
                'file (max 10MB)',
              ]}
            />
          }
        />
        <Route
          path="/analytics"
          element={
            <PlaceholderPage
              index="04"
              ticket="DIP-19"
              title="Achievement Analytics"
              description="Descriptive progress dashboard powered by Apache ECharts showing distribution by category, monthly activity trends, and recent milestones."
              endpoints={['GET /api/analytics/summary?from=YYYY-MM-DD&to=YYYY-MM-DD']}
              plannedFields={[
                'total_count',
                'by_category',
                'by_month',
                'recent_achievements',
              ]}
            />
          }
        />
        <Route
          path="/profile"
          element={
            <PlaceholderPage
              index="05"
              ticket="DIP-15"
              title="Student Profile"
              description="Personal academic dossier displaying and updating your institutional affiliation, specialization, course year, and biography."
              endpoints={['GET /api/profile', 'PUT /api/profile']}
              plannedFields={[
                'full_name',
                'university',
                'major',
                'course',
                'bio',
                'avatar_url',
              ]}
            />
          }
        />
        <Route
          path="/settings"
          element={
            <PlaceholderPage
              index="06"
              ticket="DIP-18"
              title="Privacy & Settings"
              description="Visibility controls governing whether your portfolio, email address, and analytics summary are visible publicly or kept private."
              endpoints={['GET /api/settings/privacy', 'PUT /api/settings/privacy']}
              plannedFields={[
                'portfolio_visibility (public | private)',
                'show_email',
                'show_analytics',
              ]}
            />
          }
        />
      </Route>

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
