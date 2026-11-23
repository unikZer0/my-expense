import { useI18n } from '../features/i18n/I18nProvider';
import { Icon } from '../components/Icon';
import { SpendingPreview } from '../components/SpendingPreview';
interface LoginPageProps {
    googleAuthorizeUrl?: string;
    lineAuthorizeUrl?: string;
    error?: string;
    notice?: string;
    onDemo?: () => void;
}
export function LoginPage({ googleAuthorizeUrl = '/api/v1/auth/oauth/google/authorize', lineAuthorizeUrl = '/api/v1/auth/oauth/line/authorize', error = '', notice = '', onDemo, }: LoginPageProps) {
    const { tr } = useI18n();
    return <main className="login-layout">
    <section className="story-panel" aria-labelledby="story-title">
      <a className="brand" href="/" aria-label={tr("MyExpense home")}><span className="brand-icon"><Icon name="wallet" size={23}/></span>MyExpense<span className="brand-dot">.</span></a>
      <div className="story-content">
        <div className="eyebrow"><span />{tr(" LESS GUESSWORK. MORE LIVING.")}</div>
        <h1 id="story-title">{tr("Small expenses.")}<br />{tr("A clearer ")}<em>{tr("picture.")}</em></h1>
        <p className="story-description">{tr("From your morning coffee to your next adventure.")}<br className="desktop-break"/>{tr(" Make sense of where your money goes.")}</p>
        <div className="preview-wrap">
          <SpendingPreview />
          <div className="ai-note"><span className="ai-note-icon"><Icon name="sparkle"/></span><div><strong>{tr("Just say it. Track it.")}</strong><span>{tr("\u201CCoffee 60, taxi 120\u201D")}</span></div><span className="ai-note-check" aria-hidden="true">✓</span></div>
          <span className="decor-star" aria-hidden="true">✳</span>
        </div>
      </div>
      <div className="story-footer"><span className="footer-line"/>{tr(" A little more mindful, every day.")}</div>
    </section>
    <section className="signin-panel" aria-labelledby="signin-title">
      <div className="signin-top"><span>{tr("Your everyday money companion")}</span><span className="small-sparkle" aria-hidden="true">✧</span></div>
      <div className="signin-content">
        <span className="welcome-icon"><Icon name="wallet" size={28}/></span>
        <p className="signin-eyebrow">{tr("LET\u2019S MAKE ROOM FOR CLARITY")}</p>
        <h2 id="signin-title">{tr("Welcome to MyExpense")}</h2>
        <p className="signin-description">{tr("A fresh perspective on your spending.")}<br />{tr("Sign in to start making it yours.")}</p>
        <div className="provider-buttons">
          {error && <p role="alert" className="login-error">{tr(error)}</p>}
          {notice && <p role="status" className="login-notice">{tr(notice)}</p>}
          <a className="provider-button google-button" href={googleAuthorizeUrl}>
            <svg className="provider-logo" width="21" height="21" viewBox="0 0 24 24" aria-hidden="true"><path fill="#4285F4" d="M21.6 12.23c0-.71-.06-1.39-.18-2.05H12v3.88h5.38a4.6 4.6 0 0 1-1.99 3.02v2.51h3.23c1.89-1.74 2.98-4.3 2.98-7.36Z"/><path fill="#34A853" d="M12 22c2.7 0 4.96-.9 6.62-2.41l-3.23-2.51c-.9.6-2.05.96-3.39.96-2.6 0-4.81-1.76-5.6-4.12H3.06v2.59A10 10 0 0 0 12 22Z"/><path fill="#FBBC05" d="M6.4 13.92a6 6 0 0 1 0-3.84V7.49H3.06a10 10 0 0 0 0 9.02l3.34-2.59Z"/><path fill="#EA4335" d="M12 5.96c1.47 0 2.79.51 3.82 1.51l2.87-2.87A9.6 9.6 0 0 0 12 2a10 10 0 0 0-8.94 5.49l3.34 2.59C7.19 7.72 9.4 5.96 12 5.96Z"/></svg>
            <span>{tr("Continue with Google")}</span><Icon name="arrow" size={18}/>
          </a>
          <a className="provider-button line-button" href={lineAuthorizeUrl}>
            <svg className="provider-logo" width="25" height="25" viewBox="0 0 32 32" aria-hidden="true"><path fill="currentColor" d="M28 14c0-6-5.4-10-12-10S4 8 4 14c0 5.2 4.4 9 10.4 9.8.4.1.8.3.7.8l-.4 2c-.1.6.2.8.7.5C20.6 24.3 28 19 28 14Z"/><text x="8" y="17" fontSize="7" fontWeight="800" fill="#06a943" fontFamily="Arial, sans-serif">LINE</text></svg>
            <span>{tr("Continue with LINE")}</span><Icon name="arrow" size={18}/>
          </a>
        </div>
        <p className="account-note">{tr("New here? Your account is created automatically")}<br className="desktop-break"/>{tr(" the first time you sign in.")}</p>
        <div className="signin-divider"/>
        <div className="privacy-note"><Icon name="lock" size={16}/><span>{tr("Your spending is personal. Let\u2019s keep it that way.")}</span></div>
        <a className="demo-dashboard-link" href="/dashboard" onClick={onDemo}>{tr("Explore the demo dashboard ")}<Icon name="arrow" size={14}/></a>
      </div>
      <footer className="signin-footer"><span>© {new Date().getFullYear()} MyExpense</span><span>{tr("Made for a little peace of mind ")}<span aria-hidden="true">↗</span></span></footer>
    </section>
  </main>;
}
