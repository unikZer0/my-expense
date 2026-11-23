import { useI18n } from '../features/i18n/I18nProvider';
import { Modal } from './Modal';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface LineConnectionProps { model: WorkspaceModel; }
export function LineConnection({ model: m }: LineConnectionProps) {
  const { tr } = useI18n();
  const line = m.lineConnection, loginLinked = m.oauthAccounts.includes('line');
  return <section className="dashboard-card form-card">
    <div className="section-title"><h2>{tr('Expense bot · LINE Messaging')}</h2><span className="subtle-badge">{tr('Private chat only')}</span></div>
    <p className="section-copy">{tr('Connect LINE Login once, then add the bot. Your website and bot share the same expenses. No linking code needed.')}</p>
    {line.loading && <p role="status">{tr('Loading LINE connection…')}</p>}
    {line.error && <p className="form-error" role="alert">{tr(line.error)}</p>}
    {!line.loading && line.status && !line.status.configured && <p className="info-strip">{tr('LINE Messaging is not configured yet.')}</p>}
    {line.account ? <div className="connection-row">
      <span className="connection-avatar line">LINE</span><div><h3>{tr('LINE expense bot')}</h3><p>{tr('Connected to your account')}</p></div>
      <button className="secondary-button" disabled={line.busy} onClick={() => line.setDisconnectOpen(true)}>{tr('Disconnect')}</button>
    </div> : <>
      <ol className="line-link-steps">
        <li>{tr('Connect LINE Login to this MyExpense account.')}{loginLinked && <span className="subtle-badge">{tr('Connected to your account')}</span>}</li>
        <li>{tr('Add the official bot as a friend and open its private chat.')}</li>
        <li>{tr('Send an expense. Complete entries save immediately with Cancel and Edit actions.')}</li>
      </ol>
      <div className="form-actions">
        {!loginLinked && <button className="primary-button" disabled={m.auth.busy || m.auth.providers?.line === false} onClick={() => m.linkProvider('line')}>{tr('Connect LINE Login')}</button>}
        {line.status?.add_friend_url && <a className="secondary-button" href={line.status.add_friend_url} target="_blank" rel="noreferrer">{tr('Add LINE bot')}</a>}
      </div>
      <p className="page-footnote">{tr('Already friends? Send a message to connect. After disconnecting, remove and add the bot again to reconnect.')}</p>
    </>}
    <p className="page-footnote">{tr('Complete LINE expenses save immediately. Use Cancel to undo or Edit to make changes.')}</p>
    <div className="form-actions"><button className="text-button" disabled={line.loading || line.busy} onClick={line.reload}>{tr('Refresh connection')}</button></div>
    {line.disconnectOpen && <Modal title={tr('Disconnect LINE expense bot?')} onClose={() => { if (!line.busy) line.setDisconnectOpen(false); }}>
      <p>{tr('The bot will stop accessing your account. Existing expenses stay saved.')}</p>
      {line.error && <p role="alert" className="form-error">{tr(line.error)}</p>}
      <div className="modal-actions"><button className="secondary-button" disabled={line.busy} onClick={() => line.setDisconnectOpen(false)}>{tr('Keep connected')}</button><button className="danger-button" disabled={line.busy} onClick={line.disconnect}>{tr('Disconnect')}</button></div>
    </Modal>}
  </section>;
}
