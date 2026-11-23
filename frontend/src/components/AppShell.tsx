import { useI18n } from '../features/i18n/I18nProvider';
import { UserAvatar } from './UserAvatar';
import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { navigation, type WorkspaceModel } from '../features/workspace/useWorkspaceModel';
import { MobileNavigation } from './MobileNavigation';
interface AppShellProps {
    model: WorkspaceModel;
    children: ReactNode;
}
export function AppShell({ model: m, children }: AppShellProps) {
    const { tr } = useI18n();
    return <div className="dashboard-shell">
    <header className="mobile-app-header"><a className="brand" href="/dashboard"><span className="brand-icon"><Icon name="wallet" size={21}/></span>MyExpense<span className="brand-dot">.</span></a><a className="mobile-profile-link" href="/profile" aria-label={tr("Your profile")}><UserAvatar name={m.savedProfile.display_name} url={m.savedProfile.avatar_url} className="mobile-profile-avatar"/></a></header>
    <aside className="dashboard-sidebar workspace-sidebar"><a className="brand" href="/dashboard"><span className="brand-icon"><Icon name="wallet" size={23}/></span>MyExpense<span className="brand-dot">.</span></a><div className="workspace-label">{tr("YOUR WORKSPACE")}</div>
      <nav aria-label={tr("Main navigation")} lang={m.savedSettings.language}>{navigation.filter(item => item.path !== '/profile').map(item => <a href={item.path} key={item.path} className={`${m.path === item.path || (item.path === '/expenses' && m.path.startsWith('/expenses/')) ? 'nav-active' : ''} ${item.path === '/budgets' ? 'phase-start' : ''}`} aria-current={m.path === item.path ? 'page' : undefined}><Icon name={item.icon} size={18}/>{m.navLabel(item)}{!m.auth.user && (item.path === '/budgets' || item.path === '/recurring-expenses') && <small aria-hidden="true">02</small>}</a>)}</nav>
      <div className="sidebar-bottom"><a className="sidebar-profile-link" href="/profile" aria-label={tr("Your profile")} aria-current={m.path === '/profile' ? 'page' : undefined}><UserAvatar name={m.savedProfile.display_name} url={m.savedProfile.avatar_url} className="avatar"/><span className="sidebar-profile-text"><strong>{m.savedProfile.display_name}</strong><small>{tr("Profile")}</small></span></a><a className="sidebar-signout" href="/login" aria-label={m.auth.user ? tr("Sign out") : tr("Return to login")} onClick={event => { event.preventDefault(); void m.auth.logout(); }}><Icon name="logout" size={18}/></a></div>
    </aside>
    <main className="dashboard-main"><header className="dashboard-topbar"><div><span className="breadcrumb">{tr("Workspace")}</span><span className="breadcrumb-separator">/</span><strong>{tr(m.title)}</strong></div><span className="demo-badge"><span />{m.auth.user ? tr("Saved workspace") : tr(" FRONTEND PREVIEW")}</span></header>{children}</main>
    <MobileNavigation path={m.path} onAddExpense={m.auth.user ? m.expenseModel.openAdd : m.dashboard.openAdd} onLogout={() => { void m.auth.logout(); }} authenticated={!!m.auth.user} language={m.savedSettings.language}/>
  </div>;
}
