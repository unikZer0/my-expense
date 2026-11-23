import { useI18n } from '../features/i18n/I18nProvider';
import { formatExpenseAmount } from '../features/expenses/formatExpense';
import { currencies } from '../features/settings/useSettingsModel';
import { PageHeading } from '../components/PageHeading';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface IncomePageProps {
    model: WorkspaceModel;
}
export function IncomePage({ model: m }: IncomePageProps) {
    const { tr, language, locale } = useI18n(), i = m.incomeModel, d = i.data;
    const money = (value: string) => formatExpenseAmount(value, d?.currency ?? i.currency, language);
    return <div className="dashboard-content workspace-page">
 <PageHeading title="Money coming in" description="See how much you received and where it came from." notice={tr('Income is saved separately from expenses. Amounts stay in their original currency.')} action={m.auth.user ? <button className="primary-button" disabled={!i.ready} onClick={i.openNew}>{tr('Add income')}</button> : undefined}/>
 {!m.auth.user ? <p className="info-strip">{tr('Sign in to track real income.')}</p> : <>
 <section className="dashboard-card form-card"><div className="form-grid"><label>{tr('Month')}<input type="month" value={i.month} onChange={e => i.setMonth(e.target.value)}/></label><label>{tr('Currency')}<select value={i.currency} onChange={e => i.setCurrency(e.target.value)}>{currencies.map(c => <option key={c}>{c}</option>)}</select></label></div><button className="secondary-button" disabled={i.loading} onClick={() => { i.reload(); if (!i.ready)
            m.preferences.reload(); }}>{tr('Refresh')}</button></section>
 {i.loading && <p role="status">{tr('Loading income…')}</p>}{i.error && !i.draft && !i.deleteTarget && <p className="form-error" role="alert">{tr(i.error)}</p>}
 {d && !i.loading && !i.error && <><section className="metric-grid"><article className="metric-card metric-featured"><div>{tr('Income received')}</div><strong className="report-amount">{money(d.summary.received)}</strong></article><article className="metric-card"><div>{tr('Total spending')}</div><strong className="report-amount">{money(d.summary.spent)}</strong></article><article className="metric-card"><div>{tr('Net change')}</div><strong className="report-amount">{money(d.summary.net)}</strong><small>{tr('Income minus expenses, not your bank balance.')}</small></article></section>
 <section className="dashboard-card form-card"><h2>{tr('Where your income came from')}</h2><div className="report-breakdown">{d.summary.sources.map(source => <div key={source.source}><div><span>{source.source}</span><strong>{money(source.total)}</strong></div><progress max={100} value={Number(d.summary.received) > 0 ? Number(source.total) / Number(d.summary.received) * 100 : 0}/><small>{source.count} {tr('Transactions')}</small></div>)}</div>{!d.summary.sources.length && <p>{tr('No income recorded for this month and currency.')}</p>}</section>
 <section className="dashboard-card expenses-card"><div className="card-heading"><h2>{tr('Income records')}</h2><span>{d.timezone}</span></div><div className="table-scroll" tabIndex={0} role="region" aria-label={tr('Income records')}><table><thead><tr><th>{tr('Income source')}</th><th>{tr('Description')}</th><th>{tr('Date')}</th><th>{tr('Amount')}</th><th>{tr('Actions')}</th></tr></thead><tbody>{d.items.map(record => <tr key={record.id}><td>{record.source}</td><td>{record.description}</td><td>{new Intl.DateTimeFormat(locale, { timeZone: d.timezone, calendar: 'gregory', dateStyle: 'medium' }).format(new Date(record.income_date))}</td><td>{formatExpenseAmount(record.amount, record.currency, language)}</td><td><div className="row-actions"><button onClick={() => i.edit(record)}>{tr('Edit')}</button><button onClick={() => { i.setError(''); i.setDeleteTarget(record); }}>{tr('Delete')}</button></div></td></tr>)}</tbody></table></div><div className="table-footer"><span>{tr('Transactions')}: {d.total}</span><div className="pagination"><button disabled={i.page <= 1} onClick={() => i.setPage(i.page - 1)}>{tr('Previous')}</button><button disabled={i.page * d.limit >= d.total} onClick={() => i.setPage(i.page + 1)}>{tr('Next')}</button></div></div></section>
 </>}
 <section className="dashboard-card form-card"><h2>{tr('Record income in LINE')}</h2><p>{tr('Send /income followed by the source, amount and currency. Complete entries save immediately with Cancel and Edit.')}</p><code>/income salary 30000 THB</code></section>
 </>}
 </div>;
}
