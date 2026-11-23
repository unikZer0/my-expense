import { useIncomeModel } from '../income/useIncomeModel';
import { useSavedDashboardModel } from '../dashboard/useSavedDashboardModel';
import { usePlansModel } from '../plans/usePlansModel';
import { useEffect, useState, type MouseEvent, type FormEvent } from 'react';
import { cents, today, useDashboardModel } from '../dashboard/useDashboardModel';
import type { AuthModel } from '../auth/useAuthModel';
import { useSettingsModel } from '../settings/useSettingsModel';
import { navigationLabel } from '../settings/labels';
import { translate } from '../i18n/translations';
import { useLineConnectionModel } from '../connections/useLineConnectionModel';
import { useReportsModel } from '../reports/useReportsModel';
import { useAIParserModel } from '../ai/useAIParserModel';
import { useExpensesModel } from '../expenses/useExpensesModel';
import { useCategoriesModel, type CategoryRecord } from '../categories/useCategoriesModel';
export type { CategoryRecord } from '../categories/useCategoriesModel';

export interface Plan { id: string; name: string; amount: string; category: string; date: string; frequency: string; isSample?: boolean; }
export const navigation = [
  { path: '/dashboard', label: 'Dashboard', icon: 'grid' },
  { path: '/expenses', label: 'Expenses', icon: 'wallet' },
  { path: '/income', label: 'Income', icon: 'wallet' },
  { path: '/categories', label: 'Categories', icon: 'tag' },
  { path: '/reports', label: 'Reports', icon: 'chart' },
  { path: '/profile', label: 'Profile', icon: 'wallet' },
  { path: '/settings', label: 'Settings', icon: 'settings' },
  { path: '/budgets', label: 'Budgets', icon: 'chart' },
  { path: '/recurring-expenses', label: 'Recurring expenses', icon: 'calendar' },
] as const;
const emptyPlan = { id: '', name: '', amount: '', category: 'Food', date: today, frequency: 'Monthly' };
const validAmount = (value: string) => /^\d{1,9}(\.\d{1,2})?$/.test(value) && cents(value) > 0;

export function useWorkspaceModel(auth: AuthModel) {
  const [path, setPath] = useState(window.location.pathname.replace(/\/$/, '') || '/');
  const categoryModel = useCategoriesModel(auth.user?.id, auth.demo);
  const categoryRecords = categoryModel.records;
  const categoryDraft = categoryModel.draft;
  const setCategoryDraft = categoryModel.setDraft;
  const dashboard = useDashboardModel(categoryRecords.map(category => category.name));
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');
  const [profile, setProfile] = useState({ display_name: 'Demo explorer', email: 'explorer@example.com', avatar_url: '' });
  const [savedProfile, setSavedProfile] = useState(profile);
  useEffect(() => {
    const next = auth.user ? { display_name: auth.user.display_name, email: auth.user.email, avatar_url: auth.user.avatar_url } : { display_name: 'Demo explorer', email: 'explorer@example.com', avatar_url: '' };
    setProfile(next); setSavedProfile(next);
  }, [auth.user]);
  const lineConnection = useLineConnectionModel(auth.user?.id,path,setNotice);
  const preferences = useSettingsModel(auth.user?.id, auth.demo);
  const settings = preferences.draft;
  const setSettings = preferences.setDraft;
  const savedSettings = preferences.saved;
  const expenseModel = useExpensesModel(auth.user?.id, path, savedSettings, categoryRecords, preferences.ready && !categoryModel.loading && !categoryModel.loadError && categoryRecords.length > 0, setNotice, navigate);
  const incomeModel = useIncomeModel(auth.user?.id,path,savedSettings,preferences.ready,setNotice,navigate);
  const savedDashboard = useSavedDashboardModel(auth.user?.id,path,savedSettings,expenseModel.ready,expenseModel.revision,incomeModel.revision);
  const plansModel = usePlansModel(auth.user?.id,path,savedSettings,expenseModel.ready,categoryRecords[0]?.id ?? '',setNotice);
  const reportsModel = useReportsModel(auth.user?.id, path, savedSettings, expenseModel.ready);
  const aiParser = useAIParserModel(auth.user?.id, expenseModel.ready, setNotice, () => {expenseModel.resetFilters();expenseModel.reload();}, navigate);
  const [deletionOpen, setDeletionOpen] = useState(false);
  const [deletionText, setDeletionText] = useState('');
  const [deletionRequested, setDeletionRequested] = useState(false);
  useEffect(() => { setDeletionRequested(false); setDeletionText(''); setDeletionOpen(false); }, [auth.user?.id]);
  const [demoOAuthAccounts, setOauthAccounts] = useState(['google']);
  const oauthAccounts = auth.user ? auth.accounts.map(account => account.provider) : demoOAuthAccounts;
  const accountCreated = auth.user ? preferences.formatTimestamp(auth.user.created_at) : '';
  const accountUpdated = auth.user ? preferences.formatTimestamp(auth.user.updated_at) : '';
  const [pendingDisconnect, setPendingDisconnect] = useState<string | null>(null);
  const [linkCode, setLinkCode] = useState('');
  const [expiresAt, setExpiresAt] = useState(0);
  const [now, setNow] = useState(Date.now());
  const [messagingLinked, setMessagingLinked] = useState(false);
  const [reportPeriod, setReportPeriod] = useState('Monthly');
  const [reportStart, setReportStart] = useState(today.slice(0, 7) + '-01');
  const [reportEnd, setReportEnd] = useState(today);
  const [reportCategory, setReportCategory] = useState('');
  const [minAmount, setMinAmount] = useState('');
  const [maxAmount, setMaxAmount] = useState('');
  const [expenseStart, setExpenseStart] = useState('');
  const [expenseEnd, setExpenseEnd] = useState('');
  const [expenseSort, setExpenseSort] = useState('date-desc');
  const [page, setPage] = useState(1);
  const [budgets, setBudgets] = useState<Plan[]>([{ isSample: true, id: 'budget-food', name: 'Food for the month', amount: '5000.00', category: 'Food', date: today, frequency: 'Monthly' }]);
  const [recurring, setRecurring] = useState<Plan[]>([{ isSample: true, id: 'recurring-net', name: 'Home internet', amount: '699.00', category: 'Bills', date: today, frequency: 'Monthly' }]);
  const [planDraft, setPlanDraft] = useState<Plan | null>(null);
  const [deletePlan, setDeletePlan] = useState<Plan | null>(null);

  function navigate(destination: string) {
    if (destination === '/connections') destination = '/profile';
    history.pushState(null, '', destination); setPath(destination); setNotice(''); setError(''); setPage(1); window.scrollTo({ top: 0 });
  }
  useEffect(() => {
    if (path === '/connections') {
      history.replaceState(null, '', '/profile');
      setPath('/profile');
    }
  }, [path]);
  useEffect(() => { const onPop = () => { setPath(window.location.pathname.replace(/\/$/, '') || '/'); setNotice(''); }; window.addEventListener('popstate', onPop); return () => window.removeEventListener('popstate', onPop); }, []);
  useEffect(() => { const interval = window.setInterval(() => setNow(Date.now()), 1000); return () => clearInterval(interval); }, []);
  const fallbackTitle = navigation.find(item => path === item.path)?.label ?? (path === '/' || path === '/login' ? 'Sign in' : path.startsWith('/expenses/') ? 'Expense details' : path === '/auth/callback' ? 'Sign-in status' : 'Page not found');
  const title = translate(navigationLabel(path, fallbackTitle, savedSettings.language), savedSettings.language);
  useEffect(() => { document.title = `${title} · MyExpense`; }, [title]);
  function onNavigate(event: MouseEvent<HTMLDivElement>) {
    const anchor = (event.target as Element).closest('a');
    if (!anchor || event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey || anchor.target || anchor.hasAttribute('download')) return;
    const url = new URL(anchor.href);
    if (url.origin !== location.origin || url.pathname.startsWith('/api/') || url.hash) return;
    event.preventDefault(); navigate(url.pathname);
  }
  async function saveCategory(event: FormEvent) {
    event.preventDefault(); if (!categoryDraft) return;
    const old = categoryRecords.find(category => category.id === categoryDraft.id);
    if (!auth.user && old && old.name !== categoryDraft.name.trim() && (dashboard.expenses.some(expense => expense.category === old.name) || [...budgets, ...recurring].some(plan => plan.category === old.name))) { categoryModel.setError('This category is in use. Keep its name or reassign linked expenses and plans first.'); return; }
    if (await categoryModel.save()) setNotice(auth.user ? 'Category saved to your account.' : 'Category saved in this demo session.');
  }
  function removeCategory(category: CategoryRecord) {
    if (!auth.user && (dashboard.expenses.some(expense => expense.category === category.name) || [...budgets, ...recurring].some(plan => plan.category === category.name))) { setNotice('Reassign linked expenses, child categories, budgets, or recurring expenses before deleting this category.'); return; }
    categoryModel.setError(''); categoryModel.setDeleteTarget(category);
  }
  async function confirmDeleteCategory() {
    if (await categoryModel.remove()) setNotice(auth.user ? 'Category deleted from your account.' : 'Unused custom category removed from this demo.');
  }
  async function saveProfile(event: FormEvent) {
    event.preventDefault(); if (!profile.display_name.trim() || auth.busy) return;
    if (auth.user) {
      const updated = await auth.updateProfile({ display_name: profile.display_name, avatar_url: profile.avatar_url });
      if (updated) setNotice('Your profile has been saved.');
      return;
    }
    setSavedProfile({ ...profile, display_name: profile.display_name.trim() }); setNotice('Profile updated in this demo session.');
  }
  async function requestDeletion() {
    if (deletionText !== 'DELETE' || auth.busy) return;
    if (auth.user) { if (await auth.requestDeletion(deletionText)) setDeletionOpen(false); return; }
    setDeletionRequested(true); setDeletionOpen(false); setNotice('Demo deletion request recorded. No real account or data was deleted.');
  }
  async function saveSettings(event: FormEvent) { event.preventDefault(); if (auth.busy) return; if (await preferences.save()) setNotice(preferences.draft.language === 'th' ? (auth.user ? 'บันทึกการตั้งค่าแล้ว โดยไม่เปลี่ยนรายการเดิม' : 'บันทึกการตั้งค่าในเซสชันตัวอย่างแล้ว') : (auth.user ? 'Preferences saved to your account. Historical transactions are unchanged.' : 'Preferences saved for this demo session.')); }
  function generateCode() { setLinkCode(crypto.randomUUID().replace(/-/g, '').slice(0, 6).toUpperCase()); setExpiresAt(Date.now() + 300000); setNow(Date.now()); setNotice('Demo linking code generated. It cannot connect a real LINE account.'); }
  async function disconnect() {
    if (auth.user && pendingDisconnect && pendingDisconnect !== 'line-messaging') {
      if (await auth.unlink(pendingDisconnect)) { setPendingDisconnect(null); setNotice('Sign-in account disconnected.'); }
      return;
    }
    if (pendingDisconnect === 'line-messaging') setMessagingLinked(false);
    else if (pendingDisconnect && oauthAccounts.length > 1) setOauthAccounts(current => current.filter(provider => provider !== pendingDisconnect));
    setPendingDisconnect(null); setNotice('Demo connection removed.');
  }
  const filteredExpenses = dashboard.expenses.filter(expense => (!dashboard.category || expense.category === dashboard.category) && (expense.description + ' ' + (expense.notes ?? '')).toLowerCase().includes(dashboard.search.toLowerCase()) && (!expenseStart || expense.date >= expenseStart) && (!expenseEnd || expense.date <= expenseEnd) && (!minAmount || cents(expense.amount) >= cents(minAmount)) && (!maxAmount || cents(expense.amount) <= cents(maxAmount))).sort((a, b) => { const difference = expenseSort.startsWith('amount') ? cents(a.amount) - cents(b.amount) : a.date.localeCompare(b.date); return expenseSort.endsWith('asc') ? difference : -difference; });
  const expenseRangeError = expenseStart && expenseEnd && expenseStart > expenseEnd ? 'End date must follow start date.' : minAmount && maxAmount && cents(minAmount) > cents(maxAmount) ? 'Maximum amount must be at least the minimum.' : '';
  const pageCount = Math.max(1, Math.ceil(filteredExpenses.length / 8));
  const currentPage = Math.min(page, pageCount);
  const expenseRows = filteredExpenses.slice((currentPage - 1) * 8, currentPage * 8);
  const detail = dashboard.expenses.find(expense => path === `/expenses/${expense.id}`);
  const reportRangeError = reportStart > reportEnd ? 'End date must follow start date.' : '';
  const reportExpenses = dashboard.expenses.filter(expense => expense.date >= reportStart && expense.date <= reportEnd && (!reportCategory || expense.category === reportCategory));
  const reportTotal = reportExpenses.reduce((sum, expense) => sum + cents(expense.amount), 0);
  const reportGroups = new Map<string, { total: number; count: number }>();
  reportExpenses.forEach(expense => {
    let key = expense.date;
    if (reportPeriod === 'Monthly') key = expense.date.slice(0, 7);
    if (reportPeriod === 'Weekly') { const date = new Date(`${expense.date}T00:00:00Z`); date.setUTCDate(date.getUTCDate() - ((date.getUTCDay() + 6) % 7)); key = `Week of ${date.toISOString().slice(0, 10)}`; }
    if (reportPeriod === 'Summary') key = 'Selected period';
    const current = reportGroups.get(key) ?? { total: 0, count: 0 }; reportGroups.set(key, { total: current.total + cents(expense.amount), count: current.count + 1 });
  });
  const reportRows = [...reportGroups].sort(([a], [b]) => a.localeCompare(b)).map(([label, totals]) => ({ label, ...totals }));
  const reportCategories = categoryRecords.map(category => ({ ...category, total: reportExpenses.filter(expense => expense.category === category.name).reduce((sum, expense) => sum + cents(expense.amount), 0) }));
  function savePlan(event: FormEvent) {
    event.preventDefault(); if (!planDraft || !planDraft.name.trim() || !validAmount(planDraft.amount) || !planDraft.date) { setError('Provide a name, valid date, and positive amount with up to two decimals.'); return; }
    const setter = path === '/budgets' ? setBudgets : setRecurring;
    const next = { ...planDraft, isSample: false, id: planDraft.id || crypto.randomUUID(), name: planDraft.name.trim(), amount: (cents(planDraft.amount) / 100).toFixed(2) };
    setter(current => planDraft.id ? current.map(plan => plan.id === planDraft.id ? next : plan) : [...current, next]); setPlanDraft(null); setError(''); setNotice('Saved in this demo session. No automatic transactions will be created.');
  }
  const budgetRows = budgets.map(plan => { const spent = dashboard.expenses.filter(expense => expense.category === plan.category && expense.date.slice(0, 7) === plan.date.slice(0, 7)).reduce((sum, expense) => sum + cents(expense.amount), 0); return { ...plan, spent, percent: Math.round(spent / cents(plan.amount) * 100) }; });
  return { auth, incomeModel, savedDashboard, plansModel, lineConnection, reportsModel, aiParser, expenseModel, preferences, navLabel: (item: typeof navigation[number]) => navigationLabel(item.path, item.label, savedSettings.language), accountCreated, accountUpdated, path, title, navigate, onNavigate, dashboard, notice, setNotice, categoryRecords, categoryDraft, setCategoryDraft, categoryModel, newCategory: () => categoryModel.newCategory(), saveCategory, removeCategory, confirmDeleteCategory, error, setError,
    profile, setProfile, savedProfile, saveProfile, settings, setSettings, savedSettings, saveSettings, deletionOpen, setDeletionOpen, deletionText, setDeletionText, deletionRequested, requestDeletion, oauthAccounts, linkProvider: (provider: string) => { if (auth.user) { void auth.link(provider); return; } setOauthAccounts(current => [...new Set([...current, provider])]); setNotice('Demo provider linked. No real authentication was performed.'); }, pendingDisconnect, setPendingDisconnect, disconnect, linkCode, linkSeconds: Math.max(0, Math.ceil((expiresAt - now) / 1000)), generateCode, messagingLinked, simulateLink: () => { if (expiresAt > Date.now() && linkCode) { setMessagingLinked(true); setLinkCode(''); setNotice('LINE messaging linked in this demo only.'); } },
    reportPeriod, setReportPeriod, reportStart, setReportStart, reportEnd, setReportEnd, reportCategory, setReportCategory, reportRangeError, reportTotal, reportExpenses, reportRows, reportCategories,
    minAmount, setMinAmount, maxAmount, setMaxAmount, expenseStart, setExpenseStart, expenseEnd, setExpenseEnd, expenseSort, setExpenseSort, expenseRangeError, page: currentPage, pageCount, setPage, expenseRows, filteredExpenses, detail,
    budgetRows, recurring, planDraft, setPlanDraft, newPlan: () => { setError(''); setPlanDraft({ ...emptyPlan }); }, savePlan, deletePlan, setDeletePlan, confirmDeletePlan: () => { const setter = path === '/budgets' ? setBudgets : setRecurring; setter(current => current.filter(plan => plan.id !== deletePlan?.id)); setDeletePlan(null); } };
}
export type WorkspaceModel = ReturnType<typeof useWorkspaceModel>;
