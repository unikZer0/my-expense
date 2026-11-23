import { useI18n } from '../features/i18n/I18nProvider';
import { formatExpenseAmount } from '../features/expenses/formatExpense';
import { currencies } from '../features/settings/useSettingsModel';
import { PageHeading } from '../components/PageHeading';
import { Modal } from '../components/Modal';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface SavedPlansPageProps {
    model: WorkspaceModel;
}
export function SavedPlansPage({ model: m }: SavedPlansPageProps) {
    const { tr, language, categoryLabel } = useI18n(), p = m.plansModel, b = p.isBudget;
    const rows = p.items.filter(item => !b || item.date.slice(0, 7) === p.month);
    return <div className="dashboard-content workspace-page"><PageHeading title={b ? 'A little plan goes a long way' : 'The things that come around'} description={b ? 'Give each category a monthly spending guide.' : 'Keep an eye on the expenses that repeat.'} notice={tr(b ? 'Choose All categories for one monthly spending limit, or a category for a smaller budget. Income is tracked separately.' : 'Recurring plans are saved to your account. Automatic expenses are created only when you enable automation.')} action={<button className="primary-button" disabled={!p.ready || p.busy} onClick={p.openNew}>{tr(b ? 'New budget' : 'New recurring expense')}</button>}/>
  <div className="form-actions">{b && <label>{tr('Month')}<input type="month" value={p.month} onChange={e => p.setMonth(e.target.value)}/></label>}<button className="secondary-button" disabled={p.loading} onClick={() => { p.reload(); if (!p.ready) {
        m.preferences.reload();
        m.categoryModel.reload();
    } }}>{tr('Refresh')}</button></div>
  {(!p.ready || p.loading) && <p role="status">{tr(m.preferences.error || m.categoryModel.loadError || 'Loading saved plans…')}</p>}
  {p.error && !p.draft && !p.deleteTarget && <p role="alert" className="form-error">{tr(p.error)}</p>}
  {!p.loading && p.ready && !p.error && rows.length === 0 && <section className="dashboard-card empty-expenses"><h2>{tr('No saved plans yet.')}</h2><p>{tr('Create a plan to get started.')}</p></section>}
  <div className="plan-grid">{!p.loading && rows.map(plan => <article key={plan.id} className="dashboard-card form-card plan-card"><div className="section-title"><span className="subtle-badge">{tr(b ? 'Monthly' : plan.frequency[0].toUpperCase() + plan.frequency.slice(1))}</span>{!b && <span className="subtle-badge">{tr(plan.enabled ? 'Automation enabled' : 'Automation off')}</span>}</div><h2>{plan.name}</h2><p>{b && !plan.category_id ? tr('All categories') : categoryLabel(m.categoryRecords.find(c => c.id === plan.category_id)?.name) || tr('Unavailable category')}</p>
   <div className="plan-amount">{b ? formatExpenseAmount(plan.spent, plan.currency, language) + ' / ' : ''}{formatExpenseAmount(plan.amount, plan.currency, language)}</div>
   {b ? <><progress max={100} value={Math.min(100, Number(plan.percentage))}/><p>{plan.percentage}% · {tr('Remaining')}: {formatExpenseAmount(plan.remaining, plan.currency, language)}</p></> : <p>{tr('Next due date')}: {plan.date}</p>}
   <p className="page-footnote">{plan.timezone} · {plan.currency}</p><div className="form-actions"><button className="secondary-button" onClick={() => { p.setError(''); p.setDraft(plan); }}>{tr('Edit')}</button><button className="text-button" onClick={() => { p.setError(''); p.setDeleteTarget(plan); }}>{tr('Delete')}</button></div></article>)}</div>
  {p.draft && <Modal title={tr(b ? 'Monthly budget' : 'Recurring expense')} onClose={() => { if (!p.busy)
            p.setDraft(null); }}><form className="workspace-form" onSubmit={p.save}>
   <label>{tr('Name')}<input autoFocus required maxLength={100} value={p.draft.name} onChange={e => p.setDraft({ ...p.draft!, name: e.target.value })}/></label>
   <label>{tr('Amount')}<input required inputMode="decimal" value={p.draft.amount} onChange={e => p.setDraft({ ...p.draft!, amount: e.target.value })}/></label>
   <label>{tr('Currency')}<select value={p.draft.currency} onChange={e => p.setDraft({ ...p.draft!, currency: e.target.value })}>{currencies.map(c => <option key={c}>{c}</option>)}</select></label>
   <label>{tr('Category')}<select value={p.draft.category_id} onChange={e => p.setDraft({ ...p.draft!, category_id: e.target.value })}>{b && <option value="">{tr('All categories')}</option>}{m.categoryRecords.map(c => <option key={c.id} value={c.id}>{categoryLabel(c.name)}</option>)}</select></label>
   <label>{tr(b ? 'Date within budget month' : 'Next due date')}<input required type="date" value={p.draft.date} onChange={e => p.setDraft({ ...p.draft!, date: e.target.value })}/></label>
   {!b && <><label>{tr('Frequency')}<select value={p.draft.frequency} onChange={e => p.setDraft({ ...p.draft!, frequency: e.target.value })}>{['daily', 'weekly', 'monthly', 'yearly'].map(f => <option value={f} key={f}>{tr(f[0].toUpperCase() + f.slice(1))}</option>)}</select></label><label className="automation-option"><input type="checkbox" checked={p.draft.enabled} onChange={e => p.setDraft({ ...p.draft!, enabled: e.target.checked })}/>{tr('Automatically create due expenses')}</label><p className="page-footnote">{tr('Enabled plans create actual expenses on their due dates. Monthly dates retain the original day when possible.')}</p></>}
   <p className="page-footnote">{p.draft.timezone}</p>{p.error && <p role="alert" className="form-error">{tr(p.error)}</p>}<div className="modal-actions"><button type="button" className="secondary-button" disabled={p.busy} onClick={() => p.setDraft(null)}>{tr('Cancel')}</button><button className="primary-button" disabled={p.busy}>{tr('Save')}</button></div>
  </form></Modal>}
  {p.deleteTarget && <Modal title={tr('Delete this plan?')} onClose={() => { if (!p.busy)
        p.setDeleteTarget(null); }}><p>{p.deleteTarget.name}</p><p>{tr('Existing expenses are preserved.')}</p>{p.error && <p role="alert" className="form-error">{tr(p.error)}</p>}<div className="modal-actions"><button className="secondary-button" disabled={p.busy} onClick={() => p.setDeleteTarget(null)}>{tr('Keep plan')}</button><button className="danger-button" disabled={p.busy} onClick={p.remove}>{tr('Delete plan')}</button></div></Modal>}
 </div>;
}
