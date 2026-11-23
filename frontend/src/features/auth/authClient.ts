export interface AuthUser {
  id: string;
  display_name: string;
  email: string;
  avatar_url: string;
  status: string;
  created_at: string;
  updated_at: string;
}
export interface OAuthAccount { provider: string; provider_email: string; created_at: string; }
export interface SessionResult { access_token: string; token_type: string; expires_in: number; redirect_to: string; }
interface Envelope<T> { success: boolean; message: string; data: T; errors?: { field?: string; code: string; message: string }[] | null; }
export class AuthError extends Error { constructor(message: string, public status: number) { super(message); } }

// Access tokens live only in memory. The browser manages the HttpOnly refresh cookie.
let accessToken: string | null = null;
let refreshing: Promise<SessionResult> | null = null;

async function send<T>(path: string, init: RequestInit = {}, authenticated = false): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body) headers.set('Content-Type', 'application/json');
  if (authenticated && accessToken) headers.set('Authorization', `Bearer ${accessToken}`);
  const response = await fetch(`/api/v1${path}`, { ...init, headers, credentials: 'include' });
  let envelope: Envelope<T>;
  try { envelope = await response.json() as Envelope<T>; } catch { throw new AuthError('The sign-in service is unavailable. Please try again.', response.status); }
  if (!response.ok || !envelope.success) throw new AuthError(envelope.errors?.map(error => error.message).filter(Boolean).join(' ') || envelope.message || 'Sign-in could not be completed.', response.status);
  return envelope.data;
}

export function refreshSession(): Promise<SessionResult> {
  if (!refreshing) {
    const refresh = async () => {
      const result = await send<SessionResult>('/auth/refresh', { method: 'POST' });
      accessToken = result.access_token;
      return result;
    };
    // Serialize refreshes across tabs when supported, avoiding rotation races.
    const run = async (): Promise<SessionResult> => navigator.locks ? await navigator.locks.request('myexpense-session-refresh', refresh) : await refresh();
    refreshing = run()
      .catch(error => { accessToken = null; throw error; })
      .finally(() => { refreshing = null; });
  }
  return refreshing!;
}

export async function authRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  try { return await send<T>(path, init, true); } catch (error) {
    if (!(error instanceof AuthError) || error.status !== 401) throw error;
    await refreshSession();
    return send<T>(path, init, true);
  }
}

export async function exchangeCode(code: string): Promise<SessionResult> {
  const result = await send<SessionResult>('/auth/oauth/exchange', { method: 'POST', body: JSON.stringify({ code }) });
  accessToken = result.access_token;
  return result;
}
export const providerAvailability = () => send<{ google: boolean; line: boolean }>('/auth/providers');
export async function logoutSession() { await send('/auth/logout', { method: 'POST' }); accessToken = null; }
export function clearSessionToken() { accessToken = null; }
