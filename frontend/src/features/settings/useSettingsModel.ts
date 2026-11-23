import { useEffect, useRef, useState } from 'react';
import { authRequest } from '../auth/authClient';

export interface UserSettings { currency: string; timezone: string; language: string; date_format: string; }
export const defaultSettings: UserSettings = { currency: 'THB', timezone: 'Asia/Bangkok', language: 'en', date_format: 'DD/MM/YYYY' };
export const currencies = ['THB', 'LAK', 'USD', 'EUR', 'JPY', 'SGD'];
export const timezones = ['Asia/Bangkok', 'Asia/Singapore', 'Asia/Tokyo', 'Europe/London', 'America/New_York', 'UTC'];
export const dateFormats = ['DD/MM/YYYY', 'MM/DD/YYYY', 'YYYY-MM-DD'];
const keys: (keyof UserSettings)[] = ['currency', 'timezone', 'language', 'date_format'];

function examples(settings: UserSettings, instant: Date) {
  try {
    const parts = new Intl.DateTimeFormat('en', { timeZone: settings.timezone, calendar: 'gregory', numberingSystem: 'latn', day: '2-digit', month: '2-digit', year: 'numeric' }).formatToParts(instant);
    const part = (type: string) => parts.find(item => item.type === type)?.value ?? '';
    const date = settings.date_format.replace('DD', part('day')).replace('MM', part('month')).replace('YYYY', part('year'));
    const time = new Intl.DateTimeFormat(settings.language, { timeZone: settings.timezone, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(instant);
    const amount = new Intl.NumberFormat(settings.language, { style: 'currency', currency: settings.currency }).format(1234.5);
    return { date, time, amount };
  } catch { return { date: '—', time: '—', amount: '—' }; }
}

export function useSettingsModel(userID: string | undefined, demo: boolean) {
  const [draft, setDraft] = useState<UserSettings>({ ...defaultSettings });
  const [saved, setSaved] = useState<UserSettings>({ ...defaultSettings });
  const [loading, setLoading] = useState(!!userID);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [ready, setReady] = useState(!userID);
  const [retry, setRetry] = useState(0);
  const [instant] = useState(() => new Date());
  const identity = `${userID ?? 'demo'}:${demo}`;
  const currentIdentity = useRef(identity); currentIdentity.current = identity;
  useEffect(() => {
    let active = true;
    setDraft({ ...defaultSettings }); setSaved({ ...defaultSettings }); setError(''); setBusy(false);
    setLoading(!!userID); setReady(!userID);
    if (userID) authRequest<UserSettings>('/settings')
      .then(value => { if (active) { setDraft(value); setSaved(value); setReady(true); } })
      .catch(err => { if (active) setError(err instanceof Error ? err.message : 'Preferences could not be loaded.'); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [userID, demo, retry]);
  const dirty = keys.some(key => draft[key] !== saved[key]);
  async function save() {
    if (busy || loading || !ready || !dirty) return false;
    const owner = identity;
    setBusy(true); setError('');
    try {
      let next = { ...draft };
      if (userID) {
        const patch: Partial<UserSettings> = {};
        keys.forEach(key => { if (draft[key] !== saved[key]) patch[key] = draft[key]; });
        next = await authRequest<UserSettings>('/settings', { method: 'PATCH', body: JSON.stringify(patch) });
      } else {
        if (!currencies.includes(draft.currency) || !['en', 'th', 'lo'].includes(draft.language) || !dateFormats.includes(draft.date_format) || draft.timezone === 'Local' || !draft.timezone.trim()) throw new Error('Choose supported preference values.');
        try { new Intl.DateTimeFormat('en', { timeZone: draft.timezone }); } catch { throw new Error('Use a valid IANA timezone, such as Asia/Bangkok.'); }
      }
      if (owner !== currentIdentity.current) return false;
      setDraft(next); setSaved(next); return true;
    } catch (err) { if (owner === currentIdentity.current) setError(err instanceof Error ? err.message : 'Preferences could not be saved.'); return false; }
    finally { if (owner === currentIdentity.current) setBusy(false); }
  }
  function discard() { if (!busy) { setDraft({ ...saved }); setError(''); } }
  return { draft, setDraft, saved, loading, busy, error, ready, dirty, save, discard, reload: () => setRetry(value => value + 1), examples: examples(saved, instant), formatTimestamp: (value: string) => { const formatted = examples(saved, new Date(value)); return `${formatted.date} ${formatted.time}`; } };
}
