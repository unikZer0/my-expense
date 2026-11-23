import { useEffect, useState } from 'react';
import { AuthError, authRequest, clearSessionToken, exchangeCode, logoutSession, providerAvailability, refreshSession, type AuthUser, type OAuthAccount } from './authClient';

interface AuthSnapshot { user: AuthUser | null; accounts: OAuthAccount[]; }
let initialization: Promise<AuthSnapshot> | null = null;
const errorMessages: Record<string, string> = {
  access_denied: 'Sign-in was cancelled. You can try again whenever you’re ready.',
  provider_unavailable: 'This sign-in provider is not available yet. Please try another provider.',
  sign_in_failed: 'We couldn’t verify this sign-in. Please start again.',
  identity_conflict: 'That sign-in account is already linked to another MyExpense account.',
};

async function initialize(): Promise<AuthSnapshot> {
  let result;
  const callback = location.pathname === '/auth/callback';
  if (callback) {
    const code = new URLSearchParams(location.hash.slice(1)).get('code');
    history.replaceState(null, '', '/auth/callback');
    if (!code) throw new Error('This sign-in link has expired. Please start again.');
    result = await exchangeCode(code);
  } else {
    try { result = await refreshSession(); } catch (error) {
      if (error instanceof AuthError && error.status === 401) return { user: null, accounts: [] };
      throw error;
    }
  }
  const user = await authRequest<AuthUser>('/auth/me');
  const accounts = await authRequest<OAuthAccount[]>('/users/me/oauth-accounts');
  sessionStorage.removeItem('myexpense-demo');
  if (callback) {
    history.replaceState(null, '', result.redirect_to === '/profile' ? '/profile' : '/dashboard');
    dispatchEvent(new PopStateEvent('popstate'));
  }
  return { user, accounts };
}

export function useAuthModel() {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [accounts, setAccounts] = useState<OAuthAccount[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [logoutOpen, setLogoutOpen] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [providers, setProviders] = useState<{ google: boolean; line: boolean } | null>(null);
  const [demo, setDemo] = useState(sessionStorage.getItem('myexpense-demo') === 'true');
  useEffect(() => {
    let active = true;
    const reason = new URLSearchParams(location.hash.slice(1)).get('error');
    if (reason && location.pathname === '/login') { setError(errorMessages[reason] ?? errorMessages.sign_in_failed); history.replaceState(null, '', '/login'); }
    providerAvailability().then(value => { if (active) setProviders(value); }).catch(() => {});
    initialization ??= initialize();
    initialization.then(snapshot => { if (active) { setUser(snapshot.user); setAccounts(snapshot.accounts); if (snapshot.user) setDemo(false); } }).catch(err => { if (active) setError(err instanceof Error ? err.message : 'Sign-in is unavailable.'); }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);
  const refreshAccounts = async () => setAccounts(await authRequest<OAuthAccount[]>('/users/me/oauth-accounts'));
  async function updateProfile(patch: { display_name: string; avatar_url: string }) {
    if (busy) return null;
    setBusy(true); setError('');
    try { const updated = await authRequest<AuthUser>('/users/me', { method: 'PATCH', body: JSON.stringify(patch) }); setUser(updated); return updated; }
    catch (err) { setError(err instanceof Error ? err.message : 'Your profile could not be saved.'); return null; }
    finally { setBusy(false); }
  }
  async function requestDeletion(confirmation: string) {
    if (busy) return false;
    setBusy(true); setError('');
    try {
      await authRequest('/users/me', { method: 'DELETE', body: JSON.stringify({ confirmation }) });
      clearSessionToken(); sessionStorage.removeItem('myexpense-line-draft'); sessionStorage.removeItem('myexpense-demo'); setDemo(false); setUser(null); setAccounts([]); setLogoutOpen(false);
      setNotice('Your account deletion request has been recorded. You have been signed out of all sessions.');
      history.replaceState(null, '', '/login'); dispatchEvent(new PopStateEvent('popstate')); return true;
    } catch (err) { setError(err instanceof Error ? err.message : 'Your deletion request could not be completed.'); return false; }
    finally { setBusy(false); }
  }
  async function link(provider: string) {
    setBusy(true); setError('');
    try {
      const result = await authRequest<{ authorize_url: string }>(`/users/me/oauth-accounts/${provider}/authorize`, { method: 'POST' });
      window.location.assign(result.authorize_url);
    } catch (err) { setError(err instanceof Error ? err.message : 'Unable to link provider.'); setBusy(false); }
  }
  async function unlink(provider: string) {
    setBusy(true); setError('');
    try { await authRequest(`/users/me/oauth-accounts/${provider}`, { method: 'DELETE' }); await refreshAccounts(); return true; }
    catch (err) { setError(err instanceof Error ? err.message : 'Unable to unlink provider.'); return false; }
    finally { setBusy(false); }
  }
  function logout() { if (!busy) { setError(''); setLogoutOpen(true); } }
  function cancelLogout() { if (!busy) setLogoutOpen(false); }
  async function confirmLogout() {
    if (busy) return;
    setBusy(true); setError('');
    try {
      if (user) await logoutSession();
      sessionStorage.removeItem('myexpense-line-draft'); sessionStorage.removeItem('myexpense-demo'); setDemo(false); setUser(null); setAccounts([]);
      setLogoutOpen(false);
      history.replaceState(null, '', '/login'); dispatchEvent(new PopStateEvent('popstate'));
    } catch (err) { setError(err instanceof Error ? err.message : 'Unable to sign out. Please try again.'); }
    finally { setBusy(false); }
  }
  function enterDemo() { setNotice(''); sessionStorage.setItem('myexpense-demo', 'true'); setDemo(true); setError(''); }
  return { user, accounts, loading, busy, error, setError, notice, providers, demo, enterDemo, link, unlink, logout, logoutOpen, cancelLogout, confirmLogout, updateProfile, requestDeletion };
}
export type AuthModel = ReturnType<typeof useAuthModel>;
