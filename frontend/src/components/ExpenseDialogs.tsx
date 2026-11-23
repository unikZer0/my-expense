import { useI18n } from '../features/i18n/I18nProvider';
import { Modal } from './Modal';
import { type useDashboardModel } from '../features/dashboard/useDashboardModel';
interface ExpenseDialogsProps {
    model: ReturnType<typeof useDashboardModel>;
}
export function ExpenseDialogs({ model: m }: ExpenseDialogsProps) {
    const { tr, categoryLabel, expenseDescription } = useI18n();
    const categories = m.categoryNames;
    return <>
    {m.drafts && <Modal title={m.editingId ? tr("Edit expense") : tr("Review your expenses")} onClose={m.closeDrafts}><p className="modal-description">{tr("Amounts are in THB. Review every detail before adding to this demo.")}</p><form onSubmit={m.saveDrafts}>{m.drafts.map((draft, index) => <fieldset key={index}><legend>{tr("Expense ")}{index + 1}</legend><label>{tr("Description")}<input autoFocus={index === 0} required maxLength={200} value={draft.description} onChange={e => m.updateDraft(index, 'description', e.target.value)}/></label><div className="draft-columns"><label>{tr("Amount (THB)")}<input required inputMode="decimal" placeholder="0.00" value={draft.amount} onChange={e => m.updateDraft(index, 'amount', e.target.value)}/></label><label>{tr("Date")}<input type="date" required value={draft.date} onChange={e => m.updateDraft(index, 'date', e.target.value)}/></label></div><label>{tr("Category")}<select value={draft.category} onChange={e => m.updateDraft(index, 'category', e.target.value)}>{categories.map(category => <option key={category} value={category}>{categoryLabel(category)}</option>)}</select></label><label>{tr("Notes")}<textarea maxLength={2000} value={draft.notes ?? ''} onChange={e => m.updateDraft(index, 'notes', e.target.value)} placeholder={tr("Anything you want to remember\u2026")}/></label></fieldset>)}{m.formError && <p role="alert" className="form-error">{tr(m.formError)}</p>}<div className="modal-actions"><button type="button" className="secondary-button" onClick={m.closeDrafts}>{tr("Cancel")}</button><button className="primary-button" type="submit">{m.editingId ? tr("Save changes") : tr("Confirm & add")}</button></div></form></Modal>}
    {m.deleteTarget && <Modal title={tr("Remove this expense?")} onClose={() => m.setDeleteTarget(null)}><p className="modal-description">{tr("Remove \u201C")}{expenseDescription(m.deleteTarget)}{tr("\u201D from your demo expenses?")}</p><div className="modal-actions"><button className="secondary-button" onClick={() => m.setDeleteTarget(null)}>{tr("Keep expense")}</button><button className="danger-button" onClick={m.confirmDelete}>{tr("Remove expense")}</button></div></Modal>}
    </>;
}
