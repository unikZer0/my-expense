import { useRef, useState, type FormEvent } from 'react';

export const categories = ['Food', 'Transport', 'Shopping', 'Bills', 'Other'] as const;
export type Category = string;
export type Period = 'Today' | 'This week' | 'This month' | 'Custom';
export interface Expense { id: string; description: string; amount: string; category: Category; date: string; notes?: string; isSample?: boolean; }
export interface Draft { description: string; amount: string; category: Category; date: string; notes?: string; }
export const today = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Bangkok', year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date());
const currentMonth = today.slice(0, 7);
const day = Number(today.slice(8));
const sampleDate = (offset: number) => `${currentMonth}-${String(Math.max(1, day - offset)).padStart(2, '0')}`;
const samples: Expense[] = [
  { isSample: true, id: '1', description: 'Morning coffee', amount: '60.00', category: 'Food', date: sampleDate(0) },
  { isSample: true, id: '2', description: 'Lunch with friends', amount: '240.00', category: 'Food', date: sampleDate(0) },
  { isSample: true, id: '3', description: 'A ride home', amount: '120.00', category: 'Transport', date: sampleDate(1) },
  { isSample: true, id: '4', description: 'Weekend groceries', amount: '1250.00', category: 'Shopping', date: sampleDate(2) },
  { isSample: true, id: '5', description: 'Internet subscription', amount: '699.00', category: 'Bills', date: sampleDate(3) },
  { isSample: true, id: '6', description: 'Dinner out', amount: '480.00', category: 'Food', date: sampleDate(4) },
  { isSample: true, id: '7', description: 'BTS card top-up', amount: '300.00', category: 'Transport', date: sampleDate(5) },
  { isSample: true, id: '8', description: 'A little something', amount: '350.00', category: 'Other', date: sampleDate(5) },
];
export const cents = (amount: string) => { const [whole, fraction = ''] = amount.split('.'); return Number(whole) * 100 + Number(fraction.padEnd(2, '0')); };
export const money = (value: number) => new Intl.NumberFormat('en-TH', { style: 'currency', currency: 'THB' }).format(value / 100);
export const formatDate = (value: string) => new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric', timeZone: 'UTC' }).format(new Date(`${value}T00:00:00Z`));

function range(period: Period, start: string, end: string) {
  if (period === 'Custom') return { start, end };
  if (period === 'Today') return { start: today, end: today };
  if (period === 'This month') return { start: `${currentMonth}-01`, end: today };
  const date = new Date(`${today}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() - ((date.getUTCDay() + 6) % 7));
  return { start: date.toISOString().slice(0, 10), end: today };
}

export function useDashboardModel(categoryNames: readonly string[] = categories) {
  const [expenses, setExpenses] = useState(samples);
  const [undoSnapshot, setUndoSnapshot] = useState<Expense[] | null>(null);
  const [period, setPeriod] = useState<Period>('This month');
  const [start, setStart] = useState(`${currentMonth}-01`);
  const [end, setEnd] = useState(today);
  const [category, setCategory] = useState<Category | ''>('');
  const [search, setSearch] = useState('');
  const [selectedDate, setSelectedDate] = useState('');
  const [showAll, setShowAll] = useState(false);
  const [drafts, setDrafts] = useState<Draft[] | null>(null);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [quickText, setQuickText] = useState('');
  const [notice, setNotice] = useState('');
  const [formError, setFormError] = useState('');
  const [deleteTarget, setDeleteTarget] = useState<Expense | null>(null);
  const addButtonRef = useRef<HTMLButtonElement>(null);
  const quickButtonRef = useRef<HTMLButtonElement>(null);
  const { start: from, end: to } = range(period, start, end);
  const rangeError = from > to ? 'Choose an end date on or after the start date.' : '';
  const inRange = expenses.filter(expense => expense.date >= from && expense.date <= to);
  const total = inRange.reduce((sum, expense) => sum + cents(expense.amount), 0);
  const categoryTotals = categoryNames.map((name, index) => ({ name, value: inRange.filter(expense => expense.category === name).reduce((sum, expense) => sum + cents(expense.amount), 0), color: ['#688261', '#b0bd8a', '#e0bb83', '#9caeac', '#c9bdce'][index % 5] }));
  const days = new Map<string, number>();
  if (!rangeError) {
    const date = new Date(`${from}T00:00:00Z`);
    for (let i = 0; i < 366 && date.toISOString().slice(0, 10) <= to; i++, date.setUTCDate(date.getUTCDate() + 1)) days.set(date.toISOString().slice(0, 10), 0);
  }
  inRange.forEach(expense => days.set(expense.date, (days.get(expense.date) ?? 0) + cents(expense.amount)));
  const daily = [...days].sort(([a], [b]) => a.localeCompare(b)).map(([date, value]) => ({ date, value }));
  const maxDaily = Math.max(...daily.map(day => day.value), 1);
  let cumulative = 0;
  const categoryGradient = categoryTotals.map(category => {
    const segmentStart = cumulative;
    cumulative += total ? category.value / total * 100 : 0;
    return `${category.color} ${segmentStart}% ${cumulative}%`;
  }).join(', ');
  const filtered = inRange.filter(expense => (!category || expense.category === category) && (!selectedDate || expense.date === selectedDate) && expense.description.toLowerCase().includes(search.toLowerCase())).sort((a, b) => b.date.localeCompare(a.date));
  const topCategory = [...categoryTotals].sort((a, b) => b.value - a.value)[0] ?? null;
  const previousEnd = new Date(`${from}T00:00:00Z`);
  previousEnd.setUTCDate(previousEnd.getUTCDate() - 1);
  const duration = Math.round((Date.parse(`${to}T00:00:00Z`) - Date.parse(`${from}T00:00:00Z`)) / 86400000) + 1;
  const previousStart = new Date(previousEnd);
  previousStart.setUTCDate(previousStart.getUTCDate() - duration + 1);
  const previousTotal = expenses.filter(expense => expense.date >= previousStart.toISOString().slice(0, 10) && expense.date <= previousEnd.toISOString().slice(0, 10)).reduce((sum, expense) => sum + cents(expense.amount), 0);
  const comparison = previousTotal ? `${Math.abs((total - previousTotal) / previousTotal * 100).toFixed(1)}% ${total <= previousTotal ? 'less' : 'more'}` : 'No previous data';

  function closeDrafts() { setDrafts(null); setFormError(''); }
  function openAdd() { setEditingId(null); setDrafts([{ description: '', amount: '', category: 'Food', date: today }]); setFormError(''); }
  function edit(expense: Expense) { setEditingId(expense.id); setDrafts([{ description: expense.description, amount: expense.amount, category: expense.category, date: expense.date, notes: expense.notes ?? '' }]); setFormError(''); }
  function updateDraft(index: number, field: keyof Draft, value: string) {
    setDrafts(current => current?.map((draft, i) => i === index ? { ...draft, [field]: value } as Draft : draft) ?? null);
  }
  function saveDrafts(event: FormEvent) {
    event.preventDefault();
    if (!drafts?.length) return;
    if (drafts.some(draft => !draft.description.trim() || !/^\d{1,9}(\.\d{1,2})?$/.test(draft.amount) || cents(draft.amount) <= 0 || !draft.date || !categoryNames.includes(draft.category))) { setFormError('Add a description, valid date, category, and positive amount with up to two decimal places.'); return; }
    const records = drafts.map(draft => ({ ...draft, description: draft.description.trim(), amount: (cents(draft.amount) / 100).toFixed(2), id: editingId ?? crypto.randomUUID() }));
    setUndoSnapshot(expenses);
    setExpenses(current => editingId ? current.map(expense => expense.id === editingId ? records[0] : expense) : [...records, ...current]);
    setNotice(`${editingId ? 'Expense updated' : `${records.length} expense${records.length > 1 ? 's' : ''} added`} in this demo session. Nothing was saved to your account.`);
    closeDrafts(); setQuickText('');
  }
  function parseQuickEntry(event: FormEvent) {
    event.preventDefault();
    const parts = quickText.split(/[,\n]+/).map(part => part.trim()).filter(Boolean);
    const parsed: Draft[] = [];
    for (const part of parts) {
      const match = part.match(/^(.+?)\s+(\d{1,9}(?:\.\d{1,2})?)$/);
      if (!match || cents(match[2]) <= 0 || parts.length > 10) { setNotice('For this demo, use description + amount, separated by commas. Example: Lunch 80, coffee 60, taxi 120. Maximum 10 expenses.'); return; }
      parsed.push({ description: match[1], amount: match[2], category: /taxi|ride|bts|แท็กซี่|รถ|เดินทาง|บีทีเอส/i.test(match[1]) ? 'Transport' : /coffee|lunch|food|dinner|กาแฟ|ข้าว|อาหาร|มื้อ/i.test(match[1]) ? 'Food' : 'Other', date: today });
    }
    if (!parsed.length) return;
    setEditingId(null); setFormError(''); setDrafts(parsed);
  }
  function confirmDelete() {
    setUndoSnapshot(expenses);
    setExpenses(current => current.filter(expense => expense.id !== deleteTarget?.id)); setDeleteTarget(null); setNotice('Expense removed from this demo session.');
  }
  return { expenses, categoryNames, period, setPeriod: (value: Period) => { setPeriod(value); setSelectedDate(''); }, start, setStart, end, setEnd, rangeError, from, to, total, count: inRange.length, comparison, topCategory, categoryTotals, daily, maxDaily, categoryGradient,
    undoAvailable: undoSnapshot !== null, undo: () => { if (undoSnapshot) { setExpenses(undoSnapshot); setUndoSnapshot(null); setNotice('Last expense change undone in this demo session.'); } },
    category, setCategory, search, setSearch, selectedDate, setSelectedDate, showAll, setShowAll, filtered, rows: showAll ? filtered : filtered.slice(0, 5), drafts, editingId, formError, updateDraft, saveDrafts, closeDrafts, openAdd, edit,
    quickText, setQuickText, parseQuickEntry, notice, setNotice, deleteTarget, setDeleteTarget, confirmDelete, addButtonRef, quickButtonRef };
}
