import { useI18n } from '../features/i18n/I18nProvider';
import { currencies } from '../features/settings/useSettingsModel';
import { formatExpenseAmount } from '../features/expenses/formatExpense';
import { SpendingDonut } from '../components/SpendingDonut';
import { AIQuickEntry } from '../components/AIQuickEntry';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface SavedDashboardPageProps {
    model: WorkspaceModel;
}
export function SavedDashboardPage({ model: m }: SavedDashboardPageProps) {
    const { tr, language, locale, formatDate, categoryLabel } = useI18n(), d = m.savedDashboard, r = d.data?.report;
    const amount = (value: string) => formatExpenseAmount(value, r?.currency ?? d.currency, language);
    const peak = r?.rows.reduce((best, row) => Number(row.total) > Number(best.total) ? row : best, { total: '0' });
    const max = Math.max(1, Number(peak?.total ?? '0'));
    const graphCategories = r?.categories.map((c, i) => ({ name: c.available ? c.name : tr('Unavailable category'), value: Number(c.total) * 100, color: m.categoryRecords.find(item => item.id === c.category_id)?.color ?? ['#688261', '#b1be8e', '#e0bc86', '#9caeac', '#c8becf'][i % 5], displayAmount: amount(c.total) })) ?? [];
    return <div className="dashboard-content saved-dashboard-page">
  <div className="dashboard-heading"><div><div className="dashboard-eyebrow">{tr('A LITTLE MORE CLARITY')}</div><h1>{tr('Your spending, at a glance')}.</h1><p>{tr('Small moments add up. Here’s your bigger picture.')}</p></div><button className="primary-button" disabled={!d.ready} onClick={m.expenseModel.openAdd}>{tr('Add expense')}</button></div>
  <p className="info-strip">{tr('Your saved expenses. One original currency at a time.')}</p>
  <div className="dashboard-filters"><div className="period-tabs" aria-label={tr('Spending period')}>{['Today', 'This week', 'This month', 'Custom'].map(p => <button key={p} className={d.period === p ? 'selected' : ''} aria-pressed={d.period === p} onClick={() => { d.setPeriod(p); d.setSelectedDate(''); }}>{tr(p)}</button>)}</div><button className="secondary-button" disabled={d.loading} onClick={() => { d.reload(); if (!d.ready) {
        m.preferences.reload();
        m.categoryModel.reload();
    } }}>{tr('Refresh')}</button></div>
  <div className="form-grid filters-grid dashboard-card form-card">
   {d.period === 'Custom' && <><label>{tr('Start date')}<input type="date" value={d.start} onChange={e => d.setStart(e.target.value)}/></label><label>{tr('End date')}<input type="date" value={d.end} onChange={e => d.setEnd(e.target.value)}/></label></>}
   <label>{tr('Currency')}<select value={d.currency} onChange={e => d.setCurrency(e.target.value)}>{currencies.map(c => <option key={c}>{c}</option>)}</select></label>
   <label>{tr('Category')}<select value={d.category} onChange={e => d.setCategory(e.target.value)}><option value="">{tr('All categories')}</option>{m.categoryRecords.map(c => <option key={c.id} value={c.id}>{categoryLabel(c.name)}</option>)}</select></label>
  </div>
  {!d.ready && <p role="status">{tr(m.preferences.error || m.categoryModel.loadError || 'Loading your preferences and categories…')}</p>}
  {(d.error || d.rangeError) && <p role="alert" className="form-error">{tr(d.error || d.rangeError)}</p>}
  {d.loading && <p role="status">{tr('Loading expenses…')}</p>}
  {r && !d.loading && !d.error && !d.rangeError && <>
   <p className="page-footnote">{formatDate(r.start_date)} – {formatDate(r.end_date)} · {r.currency} · {r.timezone}</p>
   <section className="metric-grid"><article className="metric-card metric-featured"><div>{tr('Total spending')}</div><strong className="report-amount">{amount(r.total)}</strong><small>{tr('Saved expenses only')}</small></article><article className="metric-card"><div>{tr('Transactions')}</div><strong>{r.count}</strong><small>{tr('{0} average per expense', { 0: amount(r.average) })}</small></article><article className="metric-card"><div>{tr('Previous period')}</div><strong className="report-amount">{d.data?.previous.count ? amount(d.data.previous.total) : tr('No previous data')}</strong><small>{tr('Same number of days immediately before this period')}</small></article></section>
   {r.count === 0 && <p className="info-strip">{tr('No saved expenses match this range, currency, and category.')}</p>}
   <div className="dashboard-charts"><section className="dashboard-card trend-card"><div className="card-heading"><div><h2>{tr('The daily picture')}</h2><p>{tr('Your spending rhythm, one day at a time.')}</p></div></div>
    <div className="trend-plot"><div className="y-axis"><span>{amount(peak?.total ?? '0')}</span><span>{amount('0')}</span></div><div className="daily-bars">{r.rows.map(row => <button key={row.start_date} style={{ height: Math.max(Number(row.total) / max * 100, 1) + '%' }} className={d.selectedDate === row.start_date ? 'active-bar' : ''} title={formatDate(row.start_date) + ': ' + amount(row.total)} aria-label={formatDate(row.start_date) + ': ' + amount(row.total)} aria-pressed={d.selectedDate === row.start_date} onClick={() => d.setSelectedDate(d.selectedDate === row.start_date ? '' : row.start_date)}/>)}</div></div>
    <div className="trend-labels"><span>{formatDate(r.start_date)}</span><span>{tr('Click a bar to explore')}</span><span>{formatDate(r.end_date)}</span></div>
   </section><section className="dashboard-card category-card"><div className="card-heading"><h2>{tr('Where it went')}</h2></div><div className="category-content"><SpendingDonut categories={graphCategories} total={Number(r.total) * 100} currency={r.currency}/><div className="category-legend">{r.categories.map((c, i) => <button key={c.category_id} onClick={() => d.setCategory(d.category === c.category_id ? '' : c.category_id)}><i style={{ background: graphCategories[i]?.color }}/><span>{categoryLabel(c.name) || tr('Unavailable category')}</span><strong>{c.percentage}%</strong><small>{amount(c.total)}</small></button>)}</div></div></section></div>
  </>}
  {!d.category && d.data && !d.loading && !d.error && !d.rangeError && <section className="metric-grid income-metrics"><article className="metric-card"><div>{tr('Income received')}</div><strong className="report-amount">{amount(d.data.income.received)}</strong><a className="detail-link" href="/income">{tr('Where your income came from')}</a></article><article className="metric-card"><div>{tr('Net change')}</div><strong className="report-amount">{amount(d.data.income.net)}</strong><small>{tr('Income minus expenses, not your bank balance.')}</small></article></section>}
  <AIQuickEntry model={m.aiParser}/>
  <section className="dashboard-card expenses-card"><div className="card-heading"><h2>{tr('Recent expenses')}{d.selectedDate ? ' · ' + formatDate(d.selectedDate) : ''}</h2><a className="detail-link" href="/expenses">{tr('View all expenses')}</a></div>
   <div className="table-scroll" tabIndex={0} role="region" aria-label={tr('Recent expenses')}><table><thead><tr><th>{tr('Description')}</th><th>{tr('Category')}</th><th>{tr('Date')}</th><th>{tr('Amount')}</th><th>{tr('Actions')}</th></tr></thead><tbody>{!d.loading && !d.error && !d.rangeError && d.data?.recent.map(e => <tr key={e.id}><td><a className="detail-link" href={'/expenses/' + e.id}>{e.description}</a></td><td>{categoryLabel(m.categoryRecords.find(c => c.id === e.category_id)?.name) || tr('Unavailable category')}</td><td>{new Intl.DateTimeFormat(locale, { timeZone: m.savedSettings.timezone, calendar: 'gregory', dateStyle: 'medium' }).format(new Date(e.expense_date))}</td><td>{formatExpenseAmount(e.amount, e.currency, language)}</td><td><div className="row-actions"><button onClick={() => m.expenseModel.edit(e)}>{tr('Edit')}</button><button onClick={() => m.expenseModel.askDelete(e)}>{tr('Delete')}</button></div></td></tr>)}</tbody></table></div>
  </section>
 </div>;
}
