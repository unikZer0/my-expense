import { useI18n } from '../features/i18n/I18nProvider';
import { Icon } from './Icon';
import { Modal } from './Modal';
import { navigation } from '../features/workspace/useWorkspaceModel';
import { useMobileNavigation } from '../features/workspace/useMobileNavigation';
import { navigationLabel } from '../features/settings/labels';
interface MobileNavigationProps {
    path: string;
    onAddExpense: () => void;
    onLogout: () => void;
    authenticated: boolean;
    language: string;
}
export function MobileNavigation({ path, onAddExpense, onLogout, authenticated, language }: MobileNavigationProps) {
    const { tr } = useI18n();
    const model = useMobileNavigation(path);
    return <MobileNavigationView path={path} onAddExpense={onAddExpense} onLogout={onLogout} authenticated={authenticated} language={language} {...model}/>;
}
interface MobileNavigationViewProps extends MobileNavigationProps {
    isOpen: boolean;
    open: () => void;
    close: () => void;
}
function MobileNavigationView({ path, onAddExpense, onLogout, authenticated, language, isOpen, open, close }: MobileNavigationViewProps) {
    const { tr, money, formatDate, categoryLabel, expenseDescription, planName, periodLabel } = useI18n();
    const thai = language === 'th';
    const primaryPaths = ['/dashboard', '/expenses', '/reports'];
    const isMoreActive = !primaryPaths.some(item => path === item || (item === '/expenses' && path.startsWith('/expenses/')));
    return <>
    <nav className="mobile-bottom-nav" aria-label={tr("Mobile navigation")} lang={language}>
      <a href="/dashboard" aria-current={path === '/dashboard' ? 'page' : undefined}><Icon name="grid" size={21}/><span>{thai ? 'ภาพรวม' : tr("Home")}</span></a>
      <a href="/expenses" aria-current={path.startsWith('/expenses') ? 'page' : undefined}><Icon name="wallet" size={21}/><span>{thai ? 'ค่าใช้จ่าย' : tr("Expenses")}</span></a>
      <button className="mobile-add" onClick={onAddExpense} aria-label={tr("Add expense")}><span><Icon name="plus" size={24}/></span><small>{thai ? 'เพิ่ม' : tr("Add")}</small></button>
      <a href="/reports" aria-current={path === '/reports' ? 'page' : undefined}><Icon name="chart" size={21}/><span>{thai ? 'รายงาน' : tr("Reports")}</span></a>
      <button className={isMoreActive ? 'mobile-more-active' : ''} onClick={open} aria-haspopup="dialog" aria-expanded={isOpen}><Icon name="menu" size={21}/><span>{thai ? 'เพิ่มเติม' : tr("More")}</span></button>
    </nav>
    {isOpen && <Modal title={thai ? 'พื้นที่ของคุณ' : tr("Your workspace")} onClose={close} className="mobile-menu-sheet"><p className="mobile-menu-intro">{thai ? 'ทุกอย่างอยู่ในที่เดียว' : tr("A little space for everything.")}</p><nav className="mobile-menu-grid" aria-label={tr("All pages")}>{navigation.filter(item => item.path !== '/profile').map(item => <a key={item.path} href={item.path} onClick={close} aria-current={path === item.path ? 'page' : undefined}><span className="menu-tile-icon"><Icon name={item.icon} size={23}/></span><strong lang={language}>{navigationLabel(item.path, item.label, language)}</strong>{!authenticated && (item.path === '/budgets' || item.path === '/recurring-expenses') && <small>{thai ? 'ตัวอย่างระยะที่ 2' : tr("Phase 2 preview")}</small>}</a>)}</nav><a className="mobile-signout" href="/login" onClick={event => { event.preventDefault(); close(); onLogout(); }}><Icon name="logout" size={17}/> {authenticated ? (thai ? 'ออกจากระบบ' : tr("Sign out")) : (thai ? 'กลับสู่หน้าเข้าสู่ระบบ' : tr("Return to login"))}</a></Modal>}
  </>;
}
