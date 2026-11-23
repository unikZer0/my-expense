import { Modal } from './Modal';
import { useI18n } from '../features/i18n/I18nProvider';
import { currencies } from '../features/settings/useSettingsModel';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface AIReviewDialogProps {model: WorkspaceModel;}
export function AIReviewDialog({model: m}: AIReviewDialogProps) {
  const {tr,categoryLabel} = useI18n();const ai = m.aiParser;if(!ai.draft)return null;
  return <Modal title={tr('Review AI expense drafts')} onClose={ai.close}><p className="modal-description">{tr('Nothing has been saved yet. Check the amounts, currencies, dates, and categories before confirming.')}</p><p className="page-footnote">{tr('Draft expires at ')}{m.preferences.formatTimestamp(ai.draft.expiresAt)} · {ai.draft.timezone}</p>
    <form onSubmit={ai.confirm} className="workspace-form"><fieldset disabled={ai.confirming || ai.expired} className="ai-review-fields">{ai.draft.rows.map((row,index) => <fieldset key={row.key}><legend>{tr('Expense ')}{index+1}</legend>
      {ai.missing(row).length > 0 && <p className="info-strip">{tr('Some details need your input. Complete the required fields to continue.')}</p>}
      <label>{tr('Description')}<input autoFocus={index===0} required maxLength={200} value={row.description} onChange={event => ai.update(row.key,'description',event.target.value)}/></label>
      <div className="draft-columns"><label>{tr('Amount')}<input required inputMode="decimal" pattern="[0-9]{1,16}(\.[0-9]{1,4})?" value={row.amount} onChange={event => ai.update(row.key,'amount',event.target.value)}/></label><label>{tr('Currency')}<select aria-label={`${tr('Currency')} ${index+1}`} required value={row.currency} onChange={event => ai.update(row.key,'currency',event.target.value)}><option value="">{tr('Choose currency')}</option>{currencies.map(currency => <option key={currency} value={currency}>{currency}</option>)}</select></label></div>
      <label>{tr('Date')}<input type="date" required value={row.expense_date} onChange={event => ai.update(row.key,'expense_date',event.target.value)}/></label>
      <label>{tr('Category')}<select aria-label={`${tr('Category')} ${index+1}`} required value={row.category_id} onChange={event => ai.update(row.key,'category_id',event.target.value)}><option value="">{tr('Choose category')}</option>{m.categoryRecords.map(category => <option key={category.id} value={category.id}>{categoryLabel(category.name)}</option>)}</select></label>
      <label>{tr('Notes')}<textarea maxLength={2000} value={row.notes} onChange={event => ai.update(row.key,'notes',event.target.value)}/></label>
      {ai.draft!.rows.length>1 && <button type="button" className="text-button" onClick={() => ai.remove(row.key)}>{tr('Remove from draft')}</button>}
    </fieldset>)}</fieldset>
    {ai.expired && <p className="form-error" role="alert">{tr(ai.expiredMessage)}</p>}
    {ai.error && <p className="form-error" role="alert">{tr(ai.error)}</p>}
    <div className="modal-actions"><button type="button" disabled={ai.confirming} className="secondary-button" onClick={ai.close}>{tr('Cancel')}</button><button className="primary-button" disabled={ai.confirming || ai.expired || !ai.ready}>{ai.confirming ? tr('Saving…') : tr('Confirm and save all')}</button></div></form>
  </Modal>;
}
