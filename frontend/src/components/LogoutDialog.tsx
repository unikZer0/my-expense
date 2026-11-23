import { useI18n } from '../features/i18n/I18nProvider';
import { Modal } from './Modal';
import type { AuthModel } from '../features/auth/useAuthModel';
interface LogoutDialogProps {
    auth: AuthModel;
}
export function LogoutDialog({ auth }: LogoutDialogProps) {
    const { tr } = useI18n();
    if (!auth.logoutOpen)
        return null;
    return <Modal title={tr("Sign out of MyExpense?")} onClose={auth.cancelLogout}>
    <p className="modal-description">{auth.user ? tr("You can sign back in with Google or LINE whenever you\u2019re ready.") : tr("Leave the demo and return to the login page?")}</p>
    {auth.error && <p className="form-error" role="alert">{tr(auth.error)}</p>}
    <div className="modal-actions">
      <button className="secondary-button" disabled={auth.busy} onClick={auth.cancelLogout}>{tr("Stay signed in")}</button>
      <button className="primary-button" disabled={auth.busy} onClick={() => { void auth.confirmLogout(); }}>{auth.busy ? tr("Signing out\u2026") : tr("Sign out")}</button>
    </div>
  </Modal>;
}
