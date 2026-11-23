import { useI18n } from '../features/i18n/I18nProvider';
import { currencies } from '../features/settings/useSettingsModel';
import { Modal } from './Modal';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface IncomeDialogsProps {
    model: WorkspaceModel;
}
export function IncomeDialogs({ model: m }: IncomeDialogsProps) {
    const { tr } = useI18n(), i = m.incomeModel;
    return <>
 {i.draft && <Modal title={tr(i.draft.id ? 'Edit income' : 'Add income')} onClose={() => { if (!i.busy)
            i.setDraft(null); }}><form className="workspace-form" onSubmit={i.save}>
  <label>{tr('Income source')}<input autoFocus required maxLength={100} placeholder={tr('Salary, freelance client, gift…')} value={i.draft.source} onChange={e => i.setDraft({ ...i.draft!, source: e.target.value })}/></label>
  <label>{tr('Amount')}<input required inputMode="decimal" value={i.draft.amount} onChange={e => i.setDraft({ ...i.draft!, amount: e.target.value })}/></label>
  <label>{tr('Currency')}<select value={i.draft.currency} onChange={e => i.setDraft({ ...i.draft!, currency: e.target.value })}>{currencies.map(c => <option key={c}>{c}</option>)}</select></label>
  <label>{tr('Income date')}<input type="date" required value={i.draft.date} onChange={e => i.setDraft({ ...i.draft!, date: e.target.value })}/></label>
  <label>{tr('Description (optional)')}<input maxLength={200} value={i.draft.description} onChange={e => i.setDraft({ ...i.draft!, description: e.target.value })}/></label>
  <label>{tr('Notes')}<textarea maxLength={2000} value={i.draft.notes} onChange={e => i.setDraft({ ...i.draft!, notes: e.target.value })}/></label>
  {i.error && <p className="form-error" role="alert">{tr(i.error)}</p>}<div className="modal-actions"><button type="button" className="secondary-button" disabled={i.busy} onClick={() => i.setDraft(null)}>{tr('Cancel')}</button><button className="primary-button" disabled={i.busy}>{tr('Save income')}</button></div>
 </form></Modal>}
 {i.deleteTarget && <Modal title={tr('Delete income?')} onClose={() => { if (!i.busy)
        i.setDeleteTarget(null); }}><p>{i.deleteTarget.source} · {i.deleteTarget.description}</p><p>{tr('This removes the income record. Your expense records stay unchanged.')}</p>{i.error && <p role="alert" className="form-error">{tr(i.error)}</p>}<div className="modal-actions"><button className="secondary-button" disabled={i.busy} onClick={() => i.setDeleteTarget(null)}>{tr('Cancel')}</button><button className="danger-button" disabled={i.busy} onClick={i.remove}>{tr('Delete')}</button></div></Modal>}
 </>;
}
