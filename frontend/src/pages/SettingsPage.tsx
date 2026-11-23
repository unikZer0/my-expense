import { useI18n } from '../features/i18n/I18nProvider';
import { PageHeading } from '../components/PageHeading';
import { currencies, dateFormats, timezones } from '../features/settings/useSettingsModel';
import { settingsLabels } from '../features/settings/labels';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
interface SettingsPageProps {
    model: WorkspaceModel;
}
export function SettingsPage({ model: m }: SettingsPageProps) {
    const { tr } = useI18n();
    const p = m.preferences;
    const t = settingsLabels[m.savedSettings.language === 'th' ? 'th' : 'en'];
    const disabled = p.loading || p.busy || !p.ready || m.auth.busy;
    return <div className="dashboard-content workspace-page" lang={m.savedSettings.language}>
    <PageHeading title={tr(t.title)} description={tr(t.description)} notice={m.auth.user ? tr(t.notice) : undefined}/>
    {p.loading && <p role="status" className="info-strip">{tr(t.loading)}</p>}
    {p.error && <p className="form-error settings-error" role="alert">{tr(p.error)}{!p.ready && !p.loading && <button className="secondary-button" onClick={p.reload}>{tr(t.retry)}</button>}</p>}
    <form onSubmit={m.saveSettings} className="workspace-form" aria-busy={p.busy || p.loading}>
      <section className="dashboard-card form-card">
        <div className="section-title"><h2>{tr(t.regional)}</h2><span className="subtle-badge">{m.auth.user ? tr(t.stored) : tr(t.demo)}</span></div>
        <fieldset disabled={disabled} className="settings-fields"><div className="form-grid settings-grid">
          <label>{tr(t.currency)}<select id="settings-currency" aria-label={tr(t.currency)} aria-describedby="currency-help" value={m.settings.currency} onChange={e => m.setSettings({ ...m.settings, currency: e.target.value })}>{currencies.map(currency => <option key={currency} value={currency}>{currency}</option>)}</select><small id="currency-help">{tr(t.currencyHelp)}</small></label>
          <label>{tr(t.timezone)}<input id="settings-timezone" aria-label={tr(t.timezone)} aria-describedby="timezone-help" list="timezone-options" required maxLength={100} value={m.settings.timezone} onChange={e => m.setSettings({ ...m.settings, timezone: e.target.value })}/><datalist id="timezone-options">{timezones.map(timezone => <option key={timezone} value={timezone}/>)}</datalist><small id="timezone-help">{tr(t.timezoneHelp)}</small></label>
          <label>{tr(t.language)}<select id="settings-language" aria-label={tr(t.language)} aria-describedby="language-help" value={m.settings.language} onChange={e => m.setSettings({ ...m.settings, language: e.target.value })}><option value="en">{tr("English")}</option><option value="th">{tr("\u0E44\u0E17\u0E22 (Thai)")}</option><option value="lo">ລາວ (Lao)</option></select><small id="language-help">{tr(t.languageHelp)}</small></label>
          <label>{tr(t.format)}<select id="settings-date-format" aria-label={tr(t.format)} value={m.settings.date_format} onChange={e => m.setSettings({ ...m.settings, date_format: e.target.value })}>{dateFormats.map(format => <option key={format} value={format}>{format}</option>)}</select></label>
        </div></fieldset>
      </section>
      <div className="form-actions"><button className="primary-button" disabled={disabled || !p.dirty}>{p.busy ? tr(t.saving) : tr(t.save)}</button><button type="button" className="secondary-button" disabled={p.busy || p.loading || !p.dirty} onClick={p.discard}>{tr(t.discard)}</button></div>
    </form>
    <section className="dashboard-card form-card"><h2>{tr(t.preview)}</h2><p className="section-copy">{tr(t.previewHelp)}</p><dl className="settings-preview"><div><dt>{tr(t.amount)}</dt><dd data-testid="currency-preview">{p.examples.amount}</dd></div><div><dt>{tr(t.date)}</dt><dd data-testid="date-preview">{p.examples.date}</dd></div><div><dt>{tr(t.time)}</dt><dd data-testid="time-preview">{p.examples.time}</dd><small>{m.savedSettings.timezone}</small></div></dl></section>
    {!m.auth.user && <p className="info-strip">{tr(t.sample)}</p>}
    <section className="dashboard-card form-card"><h2>{tr(t.connected)}</h2><p className="section-copy">{tr(t.connectedHelp)}</p><a className="detail-link" href="/profile">{tr(t.manage)}</a></section>
  </div>;
}
