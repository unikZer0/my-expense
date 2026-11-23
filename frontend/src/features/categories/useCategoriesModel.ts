import { useEffect, useRef, useState } from 'react';
import { authRequest } from '../auth/authClient';
import { categories } from '../dashboard/useDashboardModel';

export interface CategoryRecord { id: string; name: string; parentId: string; icon: string; color: string; system: boolean; }
interface CategoryResponse { id: string; name: string; parent_id: string | null; icon: string; color: string; system: boolean; }
const initialCategories = (): CategoryRecord[] => categories.map((name, index) => ({ id: String(index), name, parentId: '', icon: 'tag', color: ['#688261', '#b0bd8a', '#e0bb83', '#9caeac', '#c9bdce'][index], system: true }));
const fromAPI = (category: CategoryResponse): CategoryRecord => ({ ...category, parentId: category.parent_id ?? '' });
const emptyCategory: CategoryRecord = { id: '', name: '', parentId: '', icon: 'tag', color: '#688261', system: false };
const failure = (error: unknown) => error instanceof Error ? error.message : 'Categories are temporarily unavailable. Please try again.';

export function useCategoriesModel(userID: string | undefined, demo: boolean) {
  const [records, setRecords] = useState<CategoryRecord[]>([]);
  const [draft, setDraft] = useState<CategoryRecord | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<CategoryRecord | null>(null);
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState(false);
  const [loadError, setLoadError] = useState('');
  const [error, setError] = useState('');
  const [revision, setRevision] = useState(0);
  const generation = useRef(0);
  useEffect(() => {
    const current = ++generation.current;
    const controller = new AbortController();
    setRecords(demo ? initialCategories() : []); setDraft(null); setDeleteTarget(null); setError(''); setLoadError(''); setBusy(false);
    if (!userID) { setLoading(false); return () => { ++generation.current; }; }
    setLoading(true);
    authRequest<CategoryResponse[]>('/categories', { signal: controller.signal })
      .then(data => { if (current === generation.current) setRecords(data.map(fromAPI)); })
      .catch(err => { if (current === generation.current) setLoadError(failure(err)); })
      .finally(() => { if (current === generation.current) setLoading(false); });
    return () => { ++generation.current; controller.abort(); };
  }, [userID, demo, revision]);

  function descendants(id: string) {
    const found = new Set<string>([id]); let changed = true;
    while (changed) { changed = false; for (const category of records) if (found.has(category.parentId) && !found.has(category.id)) { found.add(category.id); changed = true; } }
    return found;
  }
  const forbiddenParents = draft?.id ? descendants(draft.id) : new Set<string>();
  const parentOptions = records.filter(category => !forbiddenParents.has(category.id));
  const rows: { category: CategoryRecord; depth: number; ancestors: string[] }[] = [];
  const visited = new Set<string>();
  function walk(parentId: string, depth: number, ancestors: string[]) {
    for (const category of records.filter(item => item.parentId === parentId)) {
      if (visited.has(category.id)) continue;
      visited.add(category.id); rows.push({ category, depth, ancestors }); walk(category.id, depth + 1, [...ancestors, category.name]);
    }
  }
  walk('', 0, []);

  async function save() {
    if (!draft || busy || loading || loadError || (!userID && !demo)) return false;
    const name = draft.name.trim();
    if (!name || [...name].length > 50 || records.some(category => category.id !== draft.id && category.name.toLowerCase() === name.toLowerCase())) { setError('Choose a unique category name.'); return false; }
    if (draft.system) { setError('Default categories are read-only.'); return false; }
    if (draft.parentId && (!parentOptions.some(category => category.id === draft.parentId))) { setError('Choose an existing parent category or no parent.'); return false; }
    const current = generation.current; setBusy(true); setError('');
    try {
      const saved = userID ? fromAPI(await authRequest<CategoryResponse>(`/categories${draft.id ? `/${draft.id}` : ''}`, { method: draft.id ? 'PATCH' : 'POST', body: JSON.stringify({ name, parent_id: draft.parentId || null, icon: draft.icon, color: draft.color }) })) : { ...draft, id: draft.id || crypto.randomUUID(), name };
      if (current !== generation.current) return false;
      setRecords(items => draft.id ? items.map(item => item.id === draft.id ? saved : item) : [...items, saved]); setDraft(null); return true;
    } catch (err) { if (current === generation.current) setError(failure(err)); return false; }
    finally { if (current === generation.current) setBusy(false); }
  }
  async function remove() {
    if (!deleteTarget || busy || loading || loadError || deleteTarget.system || (!userID && !demo)) return false;
    const current = generation.current; setBusy(true); setError('');
    try {
      if (records.some(item => item.parentId === deleteTarget.id)) { setError('Reassign linked expenses and child categories before deleting this category.'); return false; }
      if (userID) await authRequest(`/categories/${deleteTarget.id}`, { method: 'DELETE' });
      if (current !== generation.current) return false;
      setRecords(items => items.filter(item => item.id !== deleteTarget.id)); setDeleteTarget(null); return true;
    } catch (err) { if (current === generation.current) setError(failure(err)); return false; }
    finally { if (current === generation.current) setBusy(false); }
  }
  return { records, draft, setDraft, deleteTarget, setDeleteTarget, rows, parentOptions, loading, busy, loadError, error, setError, save, remove, reload: () => setRevision(value => value + 1), newCategory: (parentId = '') => { setError(''); setDraft({ ...emptyCategory, parentId }); }, edit: (category: CategoryRecord) => { setError(''); setDraft({ ...category }); } };
}
