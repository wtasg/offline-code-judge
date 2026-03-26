import { Routes, Route, Link, useLocation } from 'react-router-dom';
import { lazy, Suspense } from 'react';
import ProblemList from './pages/ProblemList';
import Dashboard from './pages/Dashboard';
import PathsPage from './pages/PathsPage';
import ErrorBoundary from './components/ErrorBoundary';

// Lazy-load heavy pages
const ProblemPage = lazy(() => import('./pages/ProblemPage'));
const AnalyticsPage = lazy(() => import('./pages/AnalyticsPage'));
const AdminLayout = lazy(() => import('./pages/admin/AdminLayout'));
const ProblemManagement = lazy(() => import('./pages/admin/ProblemManagement'));
const PathManagement = lazy(() => import('./pages/admin/PathManagement'));
const SubmissionBrowser = lazy(() => import('./pages/admin/SubmissionBrowser'));
const AuditLogViewer = lazy(() => import('./pages/admin/AuditLogViewer'));

const Loading = () => <p className="p-6 text-gray-400">Loading...</p>;

function App() {
  const location = useLocation();

  return (
    <div className="min-h-screen bg-[var(--color-background)]">
      <nav className="border-b border-gray-800 bg-gray-950 px-6 py-3">
        <div className="flex items-center gap-6 max-w-7xl mx-auto">
          <Link to="/" className="text-lg font-bold text-white no-underline">
            Code Judge
          </Link>
          <div className="flex gap-4">
            {[
              { to: '/', label: 'Problems' },
              { to: '/paths', label: 'Paths' },
              { to: '/dashboard', label: 'Dashboard' },
              { to: '/analytics', label: 'Analytics' },
              { to: '/admin/problems', label: 'Admin' },
            ].map(({ to, label }) => (
              <Link
                key={to}
                to={to}
                className={`text-sm no-underline px-3 py-1 rounded ${
                  location.pathname === to || (to !== '/' && location.pathname.startsWith(to))
                    ? 'bg-violet-600 text-white'
                    : 'text-gray-400 hover:text-white'
                }`}
              >
                {label}
              </Link>
            ))}
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto">
        <ErrorBoundary>
          <Suspense fallback={<Loading />}>
            <Routes>
              <Route path="/" element={<ProblemList />} />
              <Route path="/problems/:id" element={<ProblemPage />} />
              <Route path="/paths" element={<PathsPage />} />
              <Route path="/dashboard" element={<Dashboard />} />
              <Route path="/analytics" element={<AnalyticsPage />} />
              <Route path="/admin" element={<AdminLayout />}>
                <Route path="problems" element={<ProblemManagement />} />
                <Route path="submissions" element={<SubmissionBrowser />} />
                <Route path="paths" element={<PathManagement />} />
                <Route path="audit" element={<AuditLogViewer />} />
              </Route>
            </Routes>
          </Suspense>
        </ErrorBoundary>
      </main>
    </div>
  );
}

export default App;
