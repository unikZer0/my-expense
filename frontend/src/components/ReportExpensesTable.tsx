import { useI18n } from '../features/i18n/I18nProvider';
import { formatExpenseAmount } from '../features/expenses/formatExpense';
import { useReportExpenses } from '../features/reports/useReportExpenses';
import type { SavedReport } from '../features/reports/useReportsModel';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';

interface ReportExpensesTableProps { model: WorkspaceModel; report: SavedReport; }
export function ReportExpensesTable({model:m,report}: ReportExpensesTableProps) {
  const {tr,categoryLabel,language} = useI18n();
  const rows = useReportExpenses(m.auth.user?.id,report);
  return <section id="report-expenses" className="dashboard-card expenses-card report-expenses-card">
    <div className="card-heading"><div><h2>{tr('Expenses in this report')}</h2><p>{tr('See what you spent on in the selected period and category.')}</p></div></div>
    {rows.loading && <p className="info-strip" role="status">{tr('Loading expenses…')}</p>}
    {!rows.loading && rows.error && <div className="form-card"><p role="alert">{tr(rows.error)}</p><button type="button" className="secondary-button" onClick={rows.reload}>{tr('Try again')}</button></div>}
    {!rows.loading && !rows.error && rows.list && <>
      <div className="table-scroll" tabIndex={0} role="region" aria-label={tr('Expenses in this report')}><table><thead><tr>
        <th scope="col">{tr('Description')}</th><th scope="col">{tr('Category')}</th><th scope="col">{tr('Date')}</th><th scope="col" className="amount-cell">{tr(report.conversion?.enabled ? 'Original amount' : 'Amount')}</th>{report.conversion?.enabled && <th scope="col" className="amount-cell">{tr('Converted amount')} · {report.currency}</th>}
      </tr></thead><tbody>{rows.list.items.map(expense => <tr key={expense.id}>
        <td><a className="detail-link" href={`/expenses/${expense.id}`}>{expense.description}</a></td>
        <td>{categoryLabel(m.categoryRecords.find(category => category.id===expense.category_id)?.name)}</td>
        <td><time dateTime={expense.expense_date}>{m.preferences.formatTimestamp(expense.expense_date)}</time></td>
        <td className="amount-cell">{formatExpenseAmount(expense.amount,expense.currency,language)} <small>{expense.currency}</small></td>
        {report.conversion?.enabled && <td className="amount-cell">{report.conversion.amounts[expense.id] !== undefined ? formatExpenseAmount(report.conversion.amounts[expense.id],report.currency,language) : tr('Refresh report')}</td>}
      </tr>)}</tbody></table></div>
      {!rows.list.items.length && <p className="info-strip">{tr('No saved expenses match this range, currency, and category.')}</p>}
      <div className="table-footer"><span>{rows.list.total} {tr('Expenses')} · {tr('Page ')}{rows.page}{tr(' of ')}{rows.pageCount} · {report.timezone}</span><div className="pagination">
        <button type="button" disabled={rows.page<=1} onClick={() => rows.setPage(rows.page-1)}>{tr('Previous')}</button>
        <button type="button" disabled={rows.page>=rows.pageCount} onClick={() => rows.setPage(rows.page+1)}>{tr('Next')}</button>
      </div></div>
    </>}
  </section>;
}