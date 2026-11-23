import { useEffect, useRef, useState, type FormEvent } from 'react';
import { authRequest } from '../auth/authClient';
import { dateInZone } from '../dashboard/useSavedDashboardModel';
import type { UserSettings } from '../settings/useSettingsModel';
export interface SavedPlan {
    id: string;
    kind: string;
    name: string;
    amount: string;
    currency: string;
    category_id: string;
    date: string;
    frequency: string;
    enabled: boolean;
    timezone: string;
    spent: string;
    remaining: string;
    percentage: string;
}
export function usePlansModel(userID: string | undefined, path: string, settings: UserSettings, ready: boolean, firstCategory: string, notify: (s: string) => void) {
    const [items, setItems] = useState<SavedPlan[]>([]), [draft, setDraft] = useState<SavedPlan | null>(null), [deleteTarget, setDeleteTarget] = useState<SavedPlan | null>(null), [loading, setLoading] = useState(false), [busy, setBusy] = useState(false), [error, setError] = useState(''), [revision, setRevision] = useState(0), [month, setMonth] = useState(() => dateInZone(settings.timezone).slice(0, 7));
    const generation = useRef(0);
    const isBudget = path === '/budgets', endpoint = isBudget ? '/budgets' : '/recurring-expenses';
    useEffect(() => { ++generation.current; setItems([]); setDraft(null); setDeleteTarget(null); setError(''); setBusy(false); setMonth(dateInZone(settings.timezone).slice(0, 7)); return () => { ++generation.current; }; }, [userID, path, settings.timezone]);
    useEffect(() => { if (!userID || !ready || !['/budgets', '/recurring-expenses'].includes(path))
        return; let active = true; const controller = new AbortController(); setLoading(true); setError(''); authRequest<SavedPlan[]>(endpoint, { signal: controller.signal }).then(rows => { if (active)
        setItems(rows); }).catch(err => { if (active)
        setError(err instanceof Error ? err.message : 'Could not load saved plans.'); }).finally(() => { if (active)
        setLoading(false); }); return () => { active = false; controller.abort(); }; }, [userID, path, ready, revision]);
    useEffect(() => { if (!userID || !['/budgets', '/recurring-expenses'].includes(path))
        return; const timer = window.setInterval(() => { if (document.visibilityState === 'visible')
        setRevision(v => v + 1); }, 30000); return () => clearInterval(timer); }, [userID, path]);
    function openNew() { setError(''); setDraft({ id: '', kind: isBudget ? 'budget' : 'recurring', name: '', amount: '', currency: settings.currency, category_id: isBudget ? '' : firstCategory, date: isBudget ? month + '-01' : dateInZone(settings.timezone), frequency: 'monthly', enabled: false, timezone: settings.timezone, spent: '0', remaining: '0', percentage: '0' }); }
    async function save(event: FormEvent) { event.preventDefault(); if (!draft || busy)
        return; const current = generation.current; setBusy(true); setError(''); const { name, amount, currency, category_id, date, frequency, enabled } = draft; try {
        await authRequest(endpoint + (draft.id ? '/' + draft.id : ''), { method: draft.id ? 'PATCH' : 'POST', body: JSON.stringify({ name, amount, currency, category_id, date, frequency, enabled }) });
        if (current === generation.current) {
            setDraft(null);
            setRevision(v => v + 1);
            notify('Plan saved to your account.');
        }
    }
    catch (err) {
        if (current === generation.current)
            setError(err instanceof Error ? err.message : 'Could not save plan.');
    }
    finally {
        if (current === generation.current)
            setBusy(false);
    } }
    async function remove() { if (!deleteTarget || busy)
        return; const current = generation.current; setBusy(true); setError(''); try {
        await authRequest(endpoint + '/' + deleteTarget.id, { method: 'DELETE' });
        if (current === generation.current) {
            setDeleteTarget(null);
            setRevision(v => v + 1);
            notify('Plan deleted. Existing expenses are preserved.');
        }
    }
    catch (err) {
        if (current === generation.current)
            setError(err instanceof Error ? err.message : 'Could not delete plan.');
    }
    finally {
        if (current === generation.current)
            setBusy(false);
    } }
    return { items, draft, setDraft, deleteTarget, setDeleteTarget, loading, busy, error, setError, isBudget, month, setMonth, ready, openNew, save, remove, reload: () => setRevision(v => v + 1) };
}
