import { AIQuickEntry } from '../components/AIQuickEntry';
import { PageHeading } from '../components/PageHeading';
import { Icon } from '../components/Icon';
import { useI18n } from '../features/i18n/I18nProvider';
import { currencies } from '../features/settings/useSettingsModel';
import { formatExpenseAmount } from '../features/expenses/formatExpense';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface SavedExpensesPageProps { model: WorkspaceModel; }
export function SavedExpensesPage({model: m}: SavedExpensesPageProps) {
  const {tr, categoryLabel, language} = useI18n(); const e = m.expenseModel;
  return <div className="dashboard-content workspace-page">
    <PageHeading title={tr('Every little expense')} description={tr('Find, review, and organise the moments behind your spending.')} notice={tr('Expenses are saved to your account in their original currency.')} action={<button className="primary-button" disabled={!e.ready || e.busy} onClick={e.openAdd}><Icon name="plus" size={17}/>{tr('Add expense')}</button>}/>
    <AIQuickEntry model={m.aiParser}/>
    <section className="dashboard-card form-card"><h2>{tr('Find your expenses')}</h2><form onSubmit={e.applyFilters}>
      <div className="form-grid filters-grid">
        <label>{tr('Search')}<input maxLength={200} value={e.filters.search} onChange={event => e.setFilters({...e.filters,search: event.target.value})} placeholder={tr('Description and notes…')}/></label>
        <label>{tr('Category')}<select aria-label={tr('Category')} value={e.filters.category_id} onChange={event => e.setFilters({...e.filters,category_id: event.target.value})}><option value="">{tr('All categories')}</option>{m.categoryRecords.map(category => <option key={category.id} value={category.id}>{categoryLabel(category.name)}</option>)}</select></label>
        <label>{tr('From')}<input type="date" value={e.filters.start_date} onChange={event => e.setFilters({...e.filters,start_date: event.target.value})}/></label>
        <label>{tr('To')}<input type="date" value={e.filters.end_date} onChange={event => e.setFilters({...e.filters,end_date: event.target.value})}/></label>
        <label>{tr('Minimum amount')}<input inputMode="decimal" value={e.filters.min_amount} onChange={event => e.setFilters({...e.filters,min_amount: event.target.value})}/></label>
        <label>{tr('Maximum amount')}<input inputMode="decimal" value={e.filters.max_amount} onChange={event => e.setFilters({...e.filters,max_amount: event.target.value})}/></label>
        <label>{tr('Sort')}<select value={e.filters.sort} onChange={event => e.setFilters({...e.filters,sort: event.target.value})}><option value="date-desc">{tr('Newest first')}</option><option value="date-asc">{tr('Oldest first')}</option><option value="amount-desc">{tr('Highest amount')}</option><option value="amount-asc">{tr('Lowest amount')}</option></select></label>
        <label>{tr('Currency')}<select aria-label={tr('Currency')} value={e.filters.currency} onChange={event => e.setFilters({...e.filters,currency: event.target.value})}><option value="">{tr('All currencies')}</option>{currencies.map(currency => <option key={currency} value={currency}>{currency}</option>)}</select></label>
      </div>
      <p className="page-footnote">{tr('Amount filters compare original amounts. Filter by currency when comparing values.')}</p>
      {e.filterError && <p role="alert" className="form-error">{tr(e.filterError)}</p>}
      <div className="form-actions"><button className="primary-button" disabled={!e.ready || e.loading}>{tr('Apply filters')}</button><button type="button" className="secondary-button" onClick={e.resetFilters}>{tr('Reset filters')}</button></div>
    </form></section>
    {!e.ready && <section className="dashboard-card form-card">{m.categoryModel.loadError || m.preferences.error ? <><p role="alert">{tr(m.categoryModel.loadError || m.preferences.error)}</p><button className="secondary-button" onClick={() => {m.categoryModel.reload();m.preferences.reload();}}>{tr('Try again')}</button></> : <p role="status">{tr('Loading your preferences and categories…')}</p>}</section>}
    {e.ready && e.loading && <p role="status">{tr('Loading expenses…')}</p>}
    {e.ready && !e.loading && e.loadError && <section className="dashboard-card form-card"><p role="alert">{tr(e.loadError)}</p><button className="secondary-button" onClick={e.reload}>{tr('Try again')}</button></section>}
    {e.ready && !e.loading && !e.loadError && <section className="dashboard-card expenses-card"><div className="card-heading"><div><h2>{tr('All expenses')}</h2><p>{e.list.total}{tr(' transactions · original currency preserved')}</p></div></div>
      <div className="table-scroll expense-table-desktop"><table><thead><tr><th scope="col">{tr('Description')}</th><th scope="col">{tr('Category')}</th><th scope="col">{tr('Date')}</th><th scope="col" className="amount-cell">{tr('Amount')}</th><th scope="col">{tr('Actions')}</th></tr></thead><tbody>{e.list.items.map(expense => <tr key={expense.id}><td><a className="detail-link" href={`/expenses/${expense.id}`}>{expense.description}</a></td><td>{categoryLabel(m.categoryRecords.find(category => category.id === expense.category_id)?.name)}</td><td>{m.preferences.formatTimestamp(expense.expense_date)}</td><td className="amount-cell">{formatExpenseAmount(expense.amount,expense.currency,language)} <small>{expense.currency}</small></td><td><div className="row-actions"><button onClick={() => e.edit(expense)} aria-label={tr('Edit {0}',{0: expense.description})}>{tr('Edit')}</button><button onClick={() => e.askDelete(expense)} aria-label={tr('Delete {0}',{0: expense.description})}>{tr('Delete')}</button></div></td></tr>)}</tbody></table></div>
      <div className="mobile-expense-list">{e.list.items.map(expense => <article className="mobile-expense-card" key={expense.id}><div className="mobile-expense-summary"><div><a href={`/expenses/${expense.id}`}>{expense.description}</a><span>{categoryLabel(m.categoryRecords.find(category => category.id === expense.category_id)?.name)}</span></div><strong>{formatExpenseAmount(expense.amount,expense.currency,language)} <small>{expense.currency}</small></strong></div><div className="mobile-expense-meta"><time dateTime={expense.expense_date}>{m.preferences.formatTimestamp(expense.expense_date)}</time><div><button onClick={() => e.edit(expense)} aria-label={tr('Edit {0}',{0: expense.description})}>{tr('Edit')}</button><button onClick={() => e.askDelete(expense)} aria-label={tr('Delete {0}',{0: expense.description})}>{tr('Delete')}</button></div></div></article>)}</div>
      {!e.list.items.length && <div className="empty-expenses"><h3>{tr('No matching expenses')}</h3><p>{tr('Try a different search or add your first expense.')}</p></div>}
      <div className="table-footer"><span>{tr('Page ')}{e.applied.page}{tr(' of ')}{e.pageCount} · {m.savedSettings.timezone}</span><div className="pagination"><button disabled={e.applied.page <= 1} onClick={() => e.setPage(e.applied.page - 1)}>{tr('Previous')}</button><button disabled={e.applied.page >= e.pageCount} onClick={() => e.setPage(e.applied.page + 1)}>{tr('Next')}</button></div></div>
    </section>}
  </div>;
}
