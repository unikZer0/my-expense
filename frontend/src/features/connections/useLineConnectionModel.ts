import { useEffect, useRef, useState } from 'react';
import { authRequest } from '../auth/authClient';
interface MessagingAccount { id: string; platform: string; created_at: string; }
interface MessagingStatus { configured: boolean; add_friend_url: string; }
export function useLineConnectionModel(userID: string | undefined, path: string, notify: (message: string) => void) {
  const [accounts, setAccounts] = useState<MessagingAccount[]>([]);
  const [status, setStatus] = useState<MessagingStatus | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(false);
  const [disconnectOpen, setDisconnectOpen] = useState(false);
  const [retry, setRetry] = useState(0);
  const generation = useRef(0), connected = useRef(false);
  useEffect(() => {
    ++generation.current; connected.current = false;
    setAccounts([]); setStatus(null); setError(''); setBusy(false); setDisconnectOpen(false);
    return () => { ++generation.current; };
  }, [userID]);
  useEffect(() => {
    if (!userID || path !== '/profile') return;
    let active = true, pending = false, initial = true;
    const controller = new AbortController();
    setLoading(true); setError('');
    async function refresh() {
      if (pending || document.visibilityState === 'hidden') return;
      pending = true;
      try {
        const [items, readiness] = await Promise.all([
          authRequest<MessagingAccount[]>('/platform-accounts', { signal: controller.signal }),
          authRequest<MessagingStatus>('/platform-accounts/line/status', { signal: controller.signal }),
        ]);
        if (!active) return;
        const linked = items.some(item => item.platform === 'line');
        if (!initial && linked && !connected.current) notify('LINE expense bot connected.');
        connected.current = linked; initial = false;
        setAccounts(items); setStatus(readiness); setError('');
      } catch (err) {
        if (active) setError(err instanceof Error ? err.message : 'LINE Messaging is temporarily unavailable. Please try again.');
      } finally { pending = false; if (active) setLoading(false); }
    }
    void refresh();
    const timer = window.setInterval(() => void refresh(), 5000);
    const visible = () => { if (document.visibilityState === 'visible') void refresh(); };
    document.addEventListener('visibilitychange', visible);
    return () => { active = false; controller.abort(); clearInterval(timer); document.removeEventListener('visibilitychange', visible); };
  }, [userID, path, retry]);
  const account = accounts.find(item => item.platform === 'line');
  async function disconnect() {
    if (!userID || !account || busy) return;
    const current = generation.current;
    setBusy(true); setError('');
    try {
      await authRequest(`/platform-accounts/${account.id}`, { method: 'DELETE' });
      if (current === generation.current) {
        connected.current = false; setAccounts(items => items.filter(item => item.id !== account.id));
        setDisconnectOpen(false); notify('LINE expense bot disconnected. Existing expenses are unchanged.');
      }
    } catch (err) {
      if (current === generation.current) setError(err instanceof Error ? err.message : 'LINE Messaging is temporarily unavailable. Please try again.');
    } finally { if (current === generation.current) setBusy(false); }
  }
  return { account, status, error, busy, loading, disconnectOpen, setDisconnectOpen, disconnect, reload: () => setRetry(value => value + 1) };
}
