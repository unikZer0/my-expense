import { IncomePage } from './pages/IncomePage';
import { IncomeDialogs } from './components/IncomeDialogs';
import { SavedDashboardPage } from './pages/SavedDashboardPage';
import { SavedPlansPage } from './pages/SavedPlansPage';
import { LoginPage } from './pages/LoginPage';
import { DashboardView } from './pages/DashboardView';
import { SavedExpensesPage } from './pages/SavedExpensesPage';
import { SavedExpenseDetailPage } from './pages/SavedExpenseDetailPage';
import { SavedExpenseDialogs } from './components/SavedExpenseDialogs';
import { ExpensesPage } from './pages/ExpensesPage';
import { ExpenseDetailPage } from './pages/ExpenseDetailPage';
import { CategoriesPage } from './pages/CategoriesPage';
import { SavedReportsPage } from './pages/SavedReportsPage';
import { ReportsPage } from './pages/ReportsPage';
import { ProfilePage } from './pages/ProfilePage';
import { SettingsPage } from './pages/SettingsPage';
import { PlansPage } from './pages/PlansPage';
import { AppShell } from './components/AppShell';
import { ExpenseDialogs } from './components/ExpenseDialogs';
import { PageHeading } from './components/PageHeading';
import { useWorkspaceModel } from './features/workspace/useWorkspaceModel';
import { useAuthModel } from './features/auth/useAuthModel';
import { AuthCallbackPage } from './pages/AuthCallbackPage';
import { AIReviewDialog } from './components/AIReviewDialog';
import { LogoutDialog } from './components/LogoutDialog';
import { I18nProvider, useI18n } from './features/i18n/I18nProvider';

export function WorkspaceApp() {
  const auth = useAuthModel();
  const model = useWorkspaceModel(auth);
  return <I18nProvider language={model.savedSettings.language}><WorkspaceContent auth={auth} model={model} /></I18nProvider>;
}

function WorkspaceContent({ auth, model }: { auth: ReturnType<typeof useAuthModel>; model: ReturnType<typeof useWorkspaceModel> }) {
  const { tr } = useI18n();
  const { path } = model;
  if (path === '/' || path === '/login') return <div onClick={model.onNavigate}><LoginPage notice={auth.notice} error={auth.error} onDemo={auth.enterDemo} /></div>;
  if (auth.loading || path === '/auth/callback') return <AuthCallbackPage loading={auth.loading} error={auth.error} />;
  if (!auth.user && !auth.demo) return <div onClick={model.onNavigate}><LoginPage notice={auth.notice} error={auth.error} onDemo={auth.enterDemo} /></div>;
  let page;
  switch (path) {
    case '/dashboard': page = auth.user ? <SavedDashboardPage model={model} /> : <DashboardView model={model.dashboard} />; break;
    case '/expenses': page = auth.user ? <SavedExpensesPage model={model} /> : <ExpensesPage model={model} />; break;
    case '/income': page = <IncomePage model={model} />; break;
    case '/categories': page = <CategoriesPage model={model} />; break;
    case '/reports': page = auth.user ? <SavedReportsPage model={model} /> : <ReportsPage model={model} />; break;
    case '/profile': page = <ProfilePage model={model} />; break;
    case '/settings': page = <SettingsPage model={model} />; break;
    case '/connections': page = <ProfilePage model={model} />; break;
    case '/budgets': case '/recurring-expenses': page = auth.user ? <SavedPlansPage model={model} /> : <PlansPage model={model} />; break;
    default: page = path.startsWith('/expenses/') ? (auth.user ? <SavedExpenseDetailPage model={model} /> : <ExpenseDetailPage model={model} />) : <div className="dashboard-content workspace-page"><PageHeading title="A little off track" description="This page doesn't exist. Let's get you back to your overview." /><a className="primary-button" href="/dashboard">{tr('Back to dashboard')}</a></div>;
  }
  return <div onClick={model.onNavigate}><AppShell model={model}>{page}{auth.error && <div className="auth-live-error" role="alert">{tr(auth.error)}<button onClick={() => auth.setError('')} aria-label={tr('Dismiss sign-in error')}>×</button></div>}{(model.notice || model.dashboard.notice) && <div className="workspace-notice" role="status">{tr(model.notice || model.dashboard.notice)}<button aria-label={tr('Dismiss notification')} onClick={() => { model.setNotice(''); model.dashboard.setNotice(''); }}>×</button></div>}</AppShell><ExpenseDialogs model={model.dashboard} /><SavedExpenseDialogs model={model} /><IncomeDialogs model={model} /><AIReviewDialog model={model} /><LogoutDialog auth={auth} /></div>;
}
