import { useI18n } from '../features/i18n/I18nProvider';
import { PageHeading } from '../components/PageHeading';
import { money, cents } from '../features/dashboard/useDashboardModel';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface ExpenseDetailPageProps {
    model: WorkspaceModel;
}
export function ExpenseDetailPage({ model: m }: ExpenseDetailPageProps) {
    const { tr, money, formatDate, categoryLabel, expenseDescription } = useI18n();
    const expense = m.detail;
    return <div className="dashboard-content workspace-page"><a href="/expenses" className="back-link">{tr("\u2190 Back to expenses")}</a><PageHeading rawTitle title={expense ? expenseDescription(expense) : tr("Expense not found")} description={tr("A closer look at one everyday moment.")}/>{expense ? <section className="dashboard-card form-card"><div className="detail-amount">{money(cents(expense.amount))}</div><dl className="detail-grid"><div><dt>{tr("Category")}</dt><dd>{categoryLabel(expense.category)}</dd></div><div><dt>{tr("Expense date")}</dt><dd>{formatDate(expense.date)}</dd></div><div><dt>{tr("Original currency")}</dt><dd>THB</dd></div><div><dt>{tr("Source")}</dt><dd>{tr("Demo workspace")}</dd></div><div><dt>{tr("Notes")}</dt><dd>{expense.notes || tr("No additional notes")}</dd></div></dl><div className="form-actions"><button className="primary-button" onClick={() => m.dashboard.edit(expense)}>{tr("Edit expense")}</button><button className="secondary-button" onClick={() => m.dashboard.setDeleteTarget(expense)}>{tr("Delete expense")}</button></div></section> : <p className="empty-expenses">{tr("This expense is not in the current demo session.")}</p>}</div>;
}
