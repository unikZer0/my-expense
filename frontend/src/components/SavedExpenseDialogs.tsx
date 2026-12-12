import { Modal } from './Modal';
import { useI18n } from '../features/i18n/I18nProvider';
import { currencies } from '../features/settings/useSettingsModel';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface SavedExpenseDialogsProps {model: WorkspaceModel;}
export function SavedExpenseDialogs({model: m}: SavedExpenseDialogsProps) {
  const {tr,categoryLabel} = useI18n(); const e = m.expenseModel;
  return <>
    {e.draft && <Modal title={e.draft.id ? tr('Edit expense') : tr('Add expense')} onClose={() => {if(!e.busy)e.setDraft(null);}}><p className="modal-description">{tr('Saved to your account. Dates without a time use midnight in your saved timezone.')} {m.savedSettings.timezone}</p><form onSubmit={e.save} className="workspace-form"><fieldset disabled={e.busy}>
      <label>{tr('Description')}<input autoFocus required maxLength={200} value={e.draft.description} onChange={event => e.setDraft({...e.draft!,description: event.target.value})}/></label>
      <div className="draft-columns"><label>{tr('Amount')}<input required inputMode="decimal" pattern="[0-9]{1,16}(\.[0-9]{1,4})?" value={e.draft.amount} onChange={event => e.setDraft({...e.draft!,amount: event.target.value})}/></label><label>{tr('Currency')}<select aria-label={tr('Currency')} value={e.draft.currency} onChange={event => e.setDraft({...e.draft!,currency: event.target.value})}>{currencies.map(currency => <option key={currency} value={currency}>{currency}</option>)}</select></label></div>
      <label>{tr('Date')}<input type="date" required value={e.draft.date} onChange={event => e.setDraft({...e.draft!,date: event.target.value})}/></label>
      <label>{tr('Category')}<select aria-label={tr('Category')} required value={e.draft.category_id} onChange={event => e.setDraft({...e.draft!,category_id: event.target.value})}>{m.categoryRecords.map(category => <option key={category.id} value={category.id}>{categoryLabel(category.name)}</option>)}</select></label>
      <label>{tr('Notes')}<textarea maxLength={2000} value={e.draft.notes} onChange={event => e.setDraft({...e.draft!,notes: event.target.value})}/></label>
      {e.error && <p role="alert" className="form-error">{tr(e.error)}</p>}<div className="modal-actions"><button type="button" className="secondary-button" onClick={() => e.setDraft(null)}>{tr('Cancel')}</button><button className="primary-button">{e.busy ? tr('Saving…') : tr('Save expense')}</button></div>
    </fieldset></form></Modal>}
    {e.deleteTarget && <Modal title={tr('Delete expense?')} onClose={() => {if(!e.busy)e.setDeleteTarget(null);}}><p>{tr('Permanently delete “{0}” from your account?',{0:e.deleteTarget.description})}</p>{e.error && <p role="alert" className="form-error">{tr(e.error)}</p>}<div className="modal-actions"><button disabled={e.busy} className="secondary-button" onClick={() => e.setDeleteTarget(null)}>{tr('Cancel')}</button><button disabled={e.busy} className="danger-button" onClick={e.remove}>{e.busy ? tr('Deleting…') : tr('Delete expense')}</button></div></Modal>}
    {e.bulkDeleteOpen && <Modal title={tr('Delete selected expenses?')} onClose={() => {if(!e.busy)e.setBulkDeleteOpen(false);}}><p>{tr('Permanently delete {0} selected expenses from your account?', {0: e.selectedIDs.length})}</p><p className="modal-description">{tr('This action cannot be undone.')}</p>{e.error && <p role="alert" className="form-error">{tr(e.error)}</p>}<div className="modal-actions"><button disabled={e.busy} className="secondary-button" onClick={() => e.setBulkDeleteOpen(false)}>{tr('Cancel')}</button><button disabled={e.busy} className="danger-button" onClick={e.removeSelected}>{e.busy ? tr('Deleting…') : tr('Delete selected')}</button></div></Modal>}
  </>;
}
