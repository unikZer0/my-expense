import { useI18n } from '../features/i18n/I18nProvider';
interface AuthCallbackPageProps {
    loading: boolean;
    error: string;
}
export function AuthCallbackPage({ loading, error }: AuthCallbackPageProps) {
    const { tr } = useI18n();
    return <main className="auth-status-page"><div className="auth-status-card"><span className="brand">MyExpense.</span><h1>{loading ? tr("Finishing your sign-in\u2026") : tr("Let\u2019s try that again")}</h1><p role={error ? 'alert' : 'status'}>{error || tr("Verifying your account and preparing your session.")}</p>{!loading && <a className="primary-button" href="/login">{tr("Return to sign in")}</a>}</div></main>;
}
