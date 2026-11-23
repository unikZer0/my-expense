import { useEffect, useRef, useState, type FormEvent } from 'react';
import { authRequest } from '../auth/authClient';
import { dateInZone } from '../dashboard/useSavedDashboardModel';
import type { UserSettings } from '../settings/useSettingsModel';
export interface IncomeRecord {
    id: string;
    amount: string;
    currency: string;
    source: string;
    description: string;
    income_date: string;
    notes: string;
    created_at: string;
    updated_at: string;
}
export interface IncomeSummary {
    received: string;
    spent: string;
    net: string;
    sources: {
        source: string;
        total: string;
        count: number;
    }[];
}
interface IncomeList {
    items: IncomeRecord[];
    total: number;
    page: number;
    limit: number;
    currency: string;
    timezone: string;
    start_date: string;
    end_date: string;
    summary: IncomeSummary;
}
interface IncomeDraft {
    id: string;
    amount: string;
    currency: string;
    source: string;
    description: string;
    date: string;
    notes: string;
    originalDate?: string;
    originalTimestamp?: string;
}
const pendingKey = 'myexpense-income-edit';
function pendingIncome() { const incoming = location.pathname === '/income' ? new URLSearchParams(location.search).get('edit') : null; const id = incoming || sessionStorage.getItem(pendingKey); if (id && /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id)) {
    if (incoming)
        sessionStorage.setItem(pendingKey, id);
    return id;
} return null; }
export function useIncomeModel(userID: string | undefined, path: string, settings: UserSettings, ready: boolean, notify: (s: string) => void, navigate: (s: string) => void) {
    const [month, setMonth] = useState(() => dateInZone(settings.timezone).slice(0, 7)), [currency, setCurrency] = useState(settings.currency), [page, setPage] = useState(1), [data, setData] = useState<IncomeList | null>(null), [draft, setDraft] = useState<IncomeDraft | null>(null), [deleteTarget, setDeleteTarget] = useState<IncomeRecord | null>(null), [loading, setLoading] = useState(false), [busy, setBusy] = useState(false), [error, setError] = useState(''), [revision, setRevision] = useState(0), [pendingID, setPendingID] = useState(pendingIncome);
    const generation = useRef(0), previousOwner = useRef(userID);
    useEffect(() => { ++generation.current; setData(null); setDraft(null); setDeleteTarget(null); setError(''); setBusy(false); setPage(1); if (!userID && previousOwner.current) {
        setPendingID(null);
        sessionStorage.removeItem(pendingKey);
    } previousOwner.current = userID; return () => { ++generation.current; }; }, [userID]);
    useEffect(() => { setMonth(dateInZone(settings.timezone).slice(0, 7)); setCurrency(settings.currency); setPage(1); setData(null); }, [userID, settings.currency, settings.timezone]);
    useEffect(() => { if (!userID || path !== '/income' || !ready)
        return; if(!month){setData(null);return;} let active = true; const controller = new AbortController(); setLoading(true); setError(''); authRequest<IncomeList>('/incomes?' + new URLSearchParams({ month, currency, page: String(page), limit: '20' }), { signal: controller.signal }).then(result => { if (active) {
        if (page > 1 && result.items.length === 0)
            setPage(p => Math.max(1, p - 1));
        else
            setData(result);
    } }).catch(err => { if (active) {
        setData(null);
        setError(err instanceof Error ? err.message : 'Income is temporarily unavailable. Please try again.');
    } }).finally(() => { if (active)
        setLoading(false); }); return () => { active = false; controller.abort(); }; }, [userID, path, ready, month, currency, page, revision, settings.timezone]);
    useEffect(() => { if (!userID || path !== '/income')
        return; const refresh = () => { if (document.visibilityState === 'visible')
        setRevision(v => v + 1); }; const timer = window.setInterval(refresh, 30000); document.addEventListener('visibilitychange', refresh); return () => { clearInterval(timer); document.removeEventListener('visibilitychange', refresh); }; }, [userID, path]);
    function edit(record: IncomeRecord) { const date = new Intl.DateTimeFormat('en-CA', { timeZone: settings.timezone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(record.income_date)); setError(''); setDraft({ id: record.id, amount: record.amount, currency: record.currency, source: record.source, description: record.description, date, notes: record.notes, originalDate: date, originalTimestamp: record.income_date }); }
    useEffect(() => { if (!userID || !ready || !pendingID)
        return; let active = true; const current = generation.current, controller = new AbortController(); authRequest<IncomeRecord>('/incomes/' + pendingID, { signal: controller.signal }).then(record => { if (active && current === generation.current) {
        navigate('/income');
        edit(record);
    } }).catch(err => { if (active && current === generation.current) {
        navigate('/income');
        setError(err instanceof Error ? err.message : 'Income not found.');
    } }).finally(() => { if (active && current === generation.current) {
        setPendingID(null);
        sessionStorage.removeItem(pendingKey);
        if (location.pathname === '/income')
            history.replaceState(null, '', '/income');
    } }); return () => { active = false; controller.abort(); }; }, [userID, ready, pendingID, settings.timezone]);
    function openNew() { setError(''); setDraft({ id: '', amount: '', currency: settings.currency, source: '', description: '', date: dateInZone(settings.timezone), notes: '' }); }
    async function save(event: FormEvent) { event.preventDefault(); if (!draft || busy)
        return; const current = generation.current; setBusy(true); setError(''); try {
        await authRequest('/incomes' + (draft.id ? '/' + draft.id : ''), { method: draft.id ? 'PATCH' : 'POST', body: JSON.stringify({ amount: draft.amount, currency: draft.currency, source: draft.source, description: draft.description, income_date: draft.originalDate === draft.date ? draft.originalTimestamp : draft.date, notes: draft.notes }) });
        if (current === generation.current) {
            setDraft(null);
            setRevision(v => v + 1);
            notify('Income saved to your account.');
        }
    }
    catch (err) {
        if (current === generation.current)
            setError(err instanceof Error ? err.message : 'Income is temporarily unavailable. Please try again.');
    }
    finally {
        if (current === generation.current)
            setBusy(false);
    } }
    async function remove() { if (!deleteTarget || busy)
        return; const current = generation.current; setBusy(true); setError(''); try {
        await authRequest('/incomes/' + deleteTarget.id, { method: 'DELETE' });
        if (current === generation.current) {
            setDeleteTarget(null);
            setRevision(v => v + 1);
            notify('Income deleted from your account.');
        }
    }
    catch (err) {
        if (current === generation.current)
            setError(err instanceof Error ? err.message : 'Income is temporarily unavailable. Please try again.');
    }
    finally {
        if (current === generation.current)
            setBusy(false);
    } }
    return { month, setMonth: (value: string) => { setMonth(value); setPage(1); }, currency, setCurrency: (value: string) => { setCurrency(value); setPage(1); }, page, setPage, data, draft, setDraft, deleteTarget, setDeleteTarget, loading, busy, error, setError, revision, ready, openNew, edit, save, remove, reload: () => setRevision(v => v + 1) };
}
