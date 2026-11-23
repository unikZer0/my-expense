import { useI18n } from '../features/i18n/I18nProvider';
import { ConnectedAccounts } from '../components/ConnectedAccounts';
import { PageHeading } from '../components/PageHeading';
import { Modal } from '../components/Modal';
import { UserAvatar } from '../components/UserAvatar';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface ProfilePageProps {
    model: WorkspaceModel;
}
export function ProfilePage({ model: m }: ProfilePageProps) {
    const { tr } = useI18n();
    return <div className="dashboard-content workspace-page">
    <PageHeading title={tr("A space that's yours")} description={tr("The little details that make MyExpense feel like you.")} notice={m.auth.user ? tr("Profile changes are saved to your account.") : undefined}/>
    <div className="two-column profile-columns">
      <section className="dashboard-card form-card">
        <div className="profile-banner">
          <UserAvatar name={m.savedProfile.display_name} url={m.savedProfile.avatar_url} className="profile-avatar"/>
          <div><h2>{m.savedProfile.display_name}</h2><p>{m.savedProfile.email || tr("No email shared by your provider")}</p></div>
          <span className="subtle-badge">{m.deletionRequested ? tr("Deletion requested \u00B7 demo") : m.auth.user?.status === 'active' ? tr("Active") : tr("Active \u00B7 demo")}</span>
        </div>
        <form className="workspace-form" onSubmit={m.saveProfile} aria-busy={m.auth.busy}>
          <label>{tr("Display name")}<input required maxLength={80} disabled={m.auth.busy} value={m.profile.display_name} onChange={e => m.setProfile({ ...m.profile, display_name: e.target.value })}/></label>
          <label>{tr("Email")}<input aria-label={tr("Email")} aria-describedby="profile-email-help" type="email" readOnly value={m.profile.email} placeholder={tr("No email shared")}/><small id="profile-email-help">{tr("Your email comes from your sign-in provider and cannot be edited here.")}</small></label>
          <label>{tr("Avatar URL")}<input aria-label={tr("Avatar URL")} aria-describedby="profile-avatar-help" type="url" maxLength={2048} disabled={m.auth.busy} placeholder="https://…" value={m.profile.avatar_url} onChange={e => m.setProfile({ ...m.profile, avatar_url: e.target.value })}/><small id="profile-avatar-help">{tr("Use an HTTPS image URL, or leave blank to use your initial.")}</small></label>
          {m.auth.error && !m.deletionOpen && <p role="alert" className="form-error profile-save-error">{tr(m.auth.error)}</p>}
          <div className="form-actions">
            <button className="primary-button" disabled={m.auth.busy}>{m.auth.busy && !m.deletionOpen ? tr("Saving\u2026") : tr("Save profile")}</button>
            <button type="button" className="secondary-button" disabled={m.auth.busy} onClick={() => { m.setProfile(m.savedProfile); m.auth.setError(''); }}>{tr("Discard changes")}</button>
          </div>
          {!m.auth.user && <p className="page-footnote">{tr("This is the demo profile. Sign in to save changes to your account.")}</p>}
        </form>
      </section>
      <aside className="dashboard-card form-card">
        <h2>{tr("Your account")}</h2>
        <dl className="detail-grid single-column">
          <div><dt>{tr("Account ID")}</dt><dd>{m.auth.user?.id ?? 'demo-explorer'}</dd></div>
          <div><dt>{tr("Account type")}</dt><dd>{m.auth.user ? tr("OAuth account") : tr("Frontend demo")}</dd></div>
          <div><dt>{tr("Status")}</dt><dd>{tr(m.auth.user?.status ?? "Demo")}</dd></div>
          <div><dt>{tr("Sign-in methods")}</dt><dd>{m.oauthAccounts.map(provider => provider === 'google' ? 'Google' : provider === 'line' ? 'LINE' : provider).join(', ')}</dd></div>
          {m.auth.user && <><div><dt>{tr("Created \u00B7 ")}{m.savedSettings.timezone}</dt><dd>{m.accountCreated}</dd></div><div><dt>{tr("Updated \u00B7 ")}{m.savedSettings.timezone}</dt><dd>{m.accountUpdated}</dd></div></>}
        </dl>
        <a className="detail-link" href="#connected-accounts">{tr("Manage connected accounts \u2192")}</a>
      </aside>
    </div>
    <ConnectedAccounts model={m}/>
    <section className="dashboard-card form-card danger-zone">
      <h2>{tr("Request account deletion")}</h2>
      <p className="section-copy">{m.auth.user ? tr("Request deletion of your MyExpense account. Your account will become pending deletion and all sessions will be signed out immediately. Your data is retained until the deletion request is processed.") : tr("Try the deletion confirmation in this demo. No real account or data will be affected.")}</p>
      <button className="danger-button" disabled={m.deletionRequested || m.auth.busy} onClick={() => { m.auth.setError(''); m.setDeletionText(''); m.setDeletionOpen(true); }}>{m.deletionRequested ? tr("Demo request recorded") : tr("Request deletion")}</button>
    </section>
    {m.deletionOpen && <Modal title={tr("Request account deletion?")} onClose={() => { if (!m.auth.busy)
            m.setDeletionOpen(false); }}>
      <p className="modal-description">{m.auth.user ? tr("Your account will be marked pending deletion and you will be signed out of every session. This requests deletion; it does not immediately erase your data. Type DELETE to confirm.") : tr("This is a demo confirmation. No real account or data will be deleted. Type DELETE to continue.")}</p>
      <label className="workspace-form">{tr("Confirmation")}<input autoFocus disabled={m.auth.busy} value={m.deletionText} onChange={e => m.setDeletionText(e.target.value)} placeholder="DELETE"/></label>
      {m.auth.error && <p className="form-error" role="alert">{tr(m.auth.error)}</p>}
      <div className="modal-actions">
        <button className="secondary-button" disabled={m.auth.busy} onClick={() => m.setDeletionOpen(false)}>{tr("Keep my account")}</button>
        <button className="danger-button" disabled={m.deletionText !== 'DELETE' || m.auth.busy} onClick={() => { void m.requestDeletion(); }}>{m.auth.busy ? tr("Requesting\u2026") : m.auth.user ? tr("Confirm deletion request") : tr("Confirm demo request")}</button>
      </div>
    </Modal>}
  </div>;
}
