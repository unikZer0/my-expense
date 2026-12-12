import { useEffect, useRef, useState, type FormEvent } from 'react';
import { authRequest } from '../auth/authClient';
import type { UserSettings } from '../settings/useSettingsModel';
import type { CategoryRecord } from '../categories/useCategoriesModel';

export interface SavedExpense { id: string; amount: string; currency: string; description: string; category_id: string; expense_date: string; notes: string; created_at: string; updated_at: string; }
interface ExpenseList { items: SavedExpense[]; total: number; page: number; limit: number; }
interface ExpenseDraft { id: string; amount: string; currency: string; description: string; category_id: string; date: string; notes: string; originalDate?: string; originalTimestamp?: string; }
interface ExpenseFilters { search: string; category_id: string; currency: string; start_date: string; end_date: string; min_amount: string; max_amount: string; sort: string; page: number; }
const emptyFilters = (): ExpenseFilters => ({ search: '', category_id: '', currency: '', start_date: '', end_date: '', min_amount: '', max_amount: '', sort: 'date-desc', page: 1 });
const errorMessage = (err: unknown) => err instanceof Error ? err.message : 'Expenses are temporarily unavailable. Please try again.';

export function useExpensesModel(userID: string | undefined, path: string, settings: UserSettings, categories: CategoryRecord[], ready: boolean, notify: (message: string) => void, navigate: (path: string) => void) {
  const [filters, setFilters] = useState(emptyFilters);
  const [applied, setApplied] = useState(emptyFilters);
  const [list, setList] = useState<ExpenseList>({ items: [], total: 0, page: 1, limit: 20 });
  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState('');
  const [filterError, setFilterError] = useState('');
  const [detail, setDetail] = useState<SavedExpense | null>(null);
  const [draft, setDraft] = useState<ExpenseDraft | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<SavedExpense | null>(null);
  const [selectedIDs, setSelectedIDs] = useState<string[]>([]);
  const [bulkDeleteOpen, setBulkDeleteOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [revision, setRevision] = useState(0);
  const generation = useRef(0);
  const isList = path === '/expenses';
  const detailID = path.startsWith('/expenses/') ? path.slice('/expenses/'.length) : '';
  useEffect(() => { ++generation.current; setFilters(emptyFilters()); setApplied(emptyFilters()); setList({items: [],total: 0,page: 1,limit: 20}); setDetail(null); setDraft(null); setDeleteTarget(null); setSelectedIDs([]); setBulkDeleteOpen(false); setError(''); setFilterError(''); setBusy(false); return () => { ++generation.current; }; }, [userID]);
  useEffect(() => { setSelectedIDs([]); setBulkDeleteOpen(false); }, [applied]);
  useEffect(() => {
    if (!userID || (!isList && !detailID) || !ready) return;
    let active = true; const controller = new AbortController();
    setLoading(true); setLoadError('');
    const params = new URLSearchParams();
    for (const key of ['search', 'category_id', 'currency', 'start_date', 'end_date', 'min_amount', 'max_amount'] as const) if (applied[key]) params.set(key, applied[key]);
    const [sortBy, sortOrder] = applied.sort.split('-'); params.set('sort_by', sortBy); params.set('sort_order', sortOrder.toUpperCase()); params.set('page', String(applied.page)); params.set('limit', '20');
    const run = async () => {
      try {
        if (detailID) { const result = await authRequest<SavedExpense>(`/expenses/${encodeURIComponent(detailID)}`, { signal: controller.signal }); if (active) setDetail(result); }
        else { const result = await authRequest<ExpenseList>(`/expenses?${params}`, { signal: controller.signal }); if (active) { const pages = Math.max(1, Math.ceil(result.total / result.limit)); if (applied.page > pages) setApplied(current => ({...current,page: pages})); else setList(result); } }
      } catch (err) { if (active) { setLoadError(errorMessage(err)); setDetail(null); } }
      finally { if (active) setLoading(false); }
    };
    void run(); return () => { active = false; controller.abort(); };
  }, [userID, isList, detailID, applied, revision, settings.timezone, ready]);

  const localDate = (date: Date) => new Intl.DateTimeFormat('en-CA', { timeZone: settings.timezone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(date);
  function openAdd() { if (!ready || !userID) return; setError(''); setDraft({ id: '', amount: '', currency: settings.currency, description: '', category_id: categories[0]?.id ?? '', date: localDate(new Date()), notes: '' }); }
  function edit(expense: SavedExpense) { setError(''); const date = localDate(new Date(expense.expense_date)); setDraft({ id: expense.id, amount: expense.amount, currency: expense.currency, description: expense.description, category_id: expense.category_id, date, notes: expense.notes, originalDate: date, originalTimestamp: expense.expense_date }); }
  async function save(event: FormEvent) {
    event.preventDefault(); if (!draft || busy || !ready || !userID) return;
    const current = generation.current; setBusy(true); setError('');
    try {
      await authRequest<SavedExpense>(`/expenses${draft.id ? `/${draft.id}` : ''}`, { method: draft.id ? 'PATCH' : 'POST', body: JSON.stringify({ amount: draft.amount, currency: draft.currency, description: draft.description, category_id: draft.category_id, expense_date: draft.date === draft.originalDate ? draft.originalTimestamp : draft.date, notes: draft.notes }) });
      if (current !== generation.current) return;
      setDraft(null); setRevision(value => value + 1); notify('Expense saved to your account.');
    } catch (err) { if (current === generation.current) setError(errorMessage(err)); }
    finally { if (current === generation.current) setBusy(false); }
  }
  async function remove() {
    if (!deleteTarget || busy || !userID) return;
    const current = generation.current; setBusy(true); setError('');
    try { await authRequest(`/expenses/${deleteTarget.id}`, { method: 'DELETE' }); if (current !== generation.current) return; setDeleteTarget(null); setRevision(value => value + 1); notify('Expense deleted from your account.'); if (detailID === deleteTarget.id) navigate('/expenses'); }
    catch (err) { if (current === generation.current) setError(errorMessage(err)); }
    finally { if (current === generation.current) setBusy(false); }
  }
  async function removeSelected() {
    if (!selectedIDs.length || busy || !userID) return;
    const current = generation.current; setBusy(true); setError('');
    try {
      const result = await authRequest<{deleted: number}>('/expenses', { method: 'DELETE', body: JSON.stringify({ ids: selectedIDs }) });
      if (current !== generation.current) return;
      setSelectedIDs([]); setBulkDeleteOpen(false); setRevision(value => value + 1); notify(`${result.deleted} expenses deleted from your account.`);
    } catch (err) { if (current === generation.current) setError(errorMessage(err)); }
    finally { if (current === generation.current) setBusy(false); }
  }
  function toggleSelected(id: string) { setSelectedIDs(current => current.includes(id) ? current.filter(value => value !== id) : [...current, id]); }
  function toggleCurrentPage() {
    const pageIDs = list.items.map(item => item.id);
    const allSelected = pageIDs.length > 0 && pageIDs.every(id => selectedIDs.includes(id));
    setSelectedIDs(current => allSelected ? current.filter(id => !pageIDs.includes(id)) : [...new Set([...current, ...pageIDs])]);
  }
  function applyFilters(event: FormEvent) { event.preventDefault(); setFilterError(''); if (filters.start_date && filters.end_date && filters.start_date > filters.end_date) { setFilterError('End date must follow start date.'); return; } setApplied({...filters,page: 1}); }
  return { revision, list, filters, setFilters, applied, applyFilters, filterError, resetFilters: () => { setFilters(emptyFilters()); setApplied(emptyFilters()); setFilterError(''); }, setPage: (page: number) => setApplied(current => ({...current,page})), pageCount: Math.max(1, Math.ceil(list.total / list.limit)), loading, loadError, detail, draft, setDraft, deleteTarget, askDelete: (expense: SavedExpense) => { setError(''); setDeleteTarget(expense); }, setDeleteTarget, selectedIDs, toggleSelected, toggleCurrentPage, allCurrentPageSelected: list.items.length > 0 && list.items.every(item => selectedIDs.includes(item.id)), bulkDeleteOpen, setBulkDeleteOpen, removeSelected, busy, error, openAdd, edit, save, remove, ready, reload: () => setRevision(value => value + 1) };
}
export type ExpensesModel = ReturnType<typeof useExpensesModel>;
