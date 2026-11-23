import { PageHeading } from '../components/PageHeading';
import { useI18n } from '../features/i18n/I18nProvider';
import { formatExpenseAmount } from '../features/expenses/formatExpense';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface SavedExpenseDetailPageProps {model: WorkspaceModel;}
export function SavedExpenseDetailPage({model: m}: SavedExpenseDetailPageProps) {
  const {tr,categoryLabel,language} = useI18n(); const e = m.expenseModel;
  return <div className="dashboard-content workspace-page"><a className="back-link" href="/expenses">{tr('← Back to expenses')}</a><PageHeading rawTitle title={e.detail && !e.loading && !e.loadError ? e.detail.description : tr('Expense details')} description={tr('A closer look at one everyday moment.')} notice={tr('Expenses are saved to your account in their original currency.')}/>
    {(!e.ready || e.loading) && <p role="status">{tr('Loading expenses…')}</p>}
    {(e.loadError || (!e.ready && (m.preferences.error || m.categoryModel.loadError))) && <section className="dashboard-card form-card"><p role="alert">{tr(e.loadError || m.preferences.error || m.categoryModel.loadError)}</p><button className="secondary-button" onClick={() => {e.reload();m.preferences.reload();m.categoryModel.reload();}}>{tr('Try again')}</button></section>}
    {e.ready && !e.loading && !e.loadError && e.detail && <section className="dashboard-card form-card"><div className="detail-amount">{formatExpenseAmount(e.detail.amount,e.detail.currency,language)}</div><dl className="detail-grid"><div><dt>{tr('Category')}</dt><dd>{categoryLabel(m.categoryRecords.find(category => category.id === e.detail?.category_id)?.name)}</dd></div><div><dt>{tr('Expense date')}</dt><dd>{m.preferences.formatTimestamp(e.detail.expense_date)} · {m.savedSettings.timezone}</dd></div><div><dt>{tr('Original currency')}</dt><dd>{e.detail.currency}</dd></div><div><dt>{tr('Notes')}</dt><dd className="expense-notes">{e.detail.notes || tr('No additional notes')}</dd></div></dl><div className="form-actions"><button className="primary-button" onClick={() => e.edit(e.detail!)}>{tr('Edit expense')}</button><button className="secondary-button" onClick={() => e.askDelete(e.detail!)}>{tr('Delete expense')}</button></div></section>}
  </div>;
}
