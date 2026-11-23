import { useEffect, useState } from 'react';
import { authRequest } from '../auth/authClient';
import type { SavedReport } from '../reports/useReportsModel';
import type { SavedExpense } from '../expenses/useExpensesModel';
import type { UserSettings } from '../settings/useSettingsModel';
import type { IncomeSummary } from '../income/useIncomeModel';
export function dateInZone(zone: string) { const parts = new Intl.DateTimeFormat('en-CA', { timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date()); const get = (type: string) => parts.find(p => p.type === type)?.value; return `${get('year')}-${get('month')}-${get('day')}`; }
const shift = (date: string, days: number) => { const d = new Date(date + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() + days); return d.toISOString().slice(0, 10); };
export function useSavedDashboardModel(userID: string | undefined, path: string, settings: UserSettings, ready: boolean, expenseRevision: number, incomeRevision: number) {
    const [period, setPeriod] = useState('This month'), [start, setStart] = useState(''), [end, setEnd] = useState(''), [currency, setCurrency] = useState(settings.currency), [category, setCategory] = useState(''), [selectedDate, setSelectedDate] = useState('');
    const [data, setData] = useState<{
        report: SavedReport;
        previous: SavedReport;
        recent: SavedExpense[];
        income: IncomeSummary;
    } | null>(null), [loading, setLoading] = useState(false), [error, setError] = useState(''), [revision, setRevision] = useState(0);
    useEffect(() => { const date = dateInZone(settings.timezone); setStart(date.slice(0, 7) + '-01'); setEnd(date); setCurrency(settings.currency); setSelectedDate(''); setCategory(''); setData(null); setError(''); }, [userID, settings.currency, settings.timezone]);
    const today = dateInZone(settings.timezone);
    let from = period === 'Today' ? today : period === 'This month' ? today.slice(0, 7) + '-01' : period === 'This week' ? shift(today, -((new Date(today + 'T00:00:00Z').getUTCDay() + 6) % 7)) : start;
    const to = period === 'Custom' ? end : today;
    const days = Math.round((Date.parse(to) - Date.parse(from)) / 86400000) + 1;
    const rangeError = !from || !to || from > to ? 'End date must follow start date.' : days > 366 ? 'Dashboard supports at most 366 days.' : '';
    useEffect(() => {
        if (!userID || path !== '/dashboard' || !ready || rangeError)
            return;
        let active = true;
        const controller = new AbortController();
        setLoading(true);
        setError('');
        setData(null);
        const params = new URLSearchParams({ start_date: from, end_date: to, currency });
        if (category)
            params.set('category_id', category);
        const prior = new URLSearchParams(params);
        prior.set('start_date', shift(from, -days));
        prior.set('end_date', shift(from, -1));
        const recent = new URLSearchParams(params);
        if (selectedDate && selectedDate >= from && selectedDate <= to) {
            recent.set('start_date', selectedDate);
            recent.set('end_date', selectedDate);
        }
        recent.set('limit', '5');
        recent.set('sort_by', 'date');
        recent.set('sort_order', 'DESC');
        Promise.all([authRequest<SavedReport>('/reports/daily?' + params, { signal: controller.signal }), authRequest<SavedReport>('/reports/summary?' + prior, { signal: controller.signal }), authRequest<{
                items: SavedExpense[];
            }>('/expenses?' + recent, { signal: controller.signal }), authRequest<{summary:IncomeSummary}>('/incomes?'+new URLSearchParams({start_date:from,end_date:to,currency,limit:'1'}),{signal:controller.signal})]).then(([report, previous, rows, income]) => { if (active)
            setData({ report, previous, recent: rows.items, income:income.summary }); }).catch(err => { if (active)
            setError(err instanceof Error ? err.message : 'Could not load saved expenses.'); }).finally(() => { if (active)
            setLoading(false); });
        return () => { active = false; controller.abort(); };
    }, [userID, path, ready, from, to, currency, category, selectedDate, revision, expenseRevision, incomeRevision, rangeError, settings.timezone]);
    useEffect(() => { if (!userID || path !== '/dashboard')
        return; const refresh = () => { if (document.visibilityState === 'visible')
        setRevision(v => v + 1); }; const timer = window.setInterval(refresh, 30000); document.addEventListener('visibilitychange', refresh); return () => { clearInterval(timer); document.removeEventListener('visibilitychange', refresh); }; }, [userID, path]);
    return { period, setPeriod, start, setStart, end, setEnd, currency, setCurrency, category, setCategory, selectedDate, setSelectedDate, from, to, data, loading, error, rangeError, ready, reload: () => setRevision(v => v + 1) };
}
