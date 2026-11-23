import { useI18n } from '../features/i18n/I18nProvider';
import type { AIParserModel } from '../features/ai/useAIParserModel';
import { Icon } from './Icon';
interface AIQuickEntryProps {model: AIParserModel;}
export function AIQuickEntry({model: m}: AIQuickEntryProps) {
  const {tr} = useI18n();
  return <section className="dashboard-card form-card ai-quick-entry"><div className="section-title"><h2><Icon name="sparkle" size={20}/> {tr('Less typing. More living.')}</h2><span className="subtle-badge">Alibaba Cloud</span></div><p className="section-copy">{tr('Describe up to 10 expenses. AI prepares a draft; you review every field before anything is saved.')}</p>
    {m.configured === null && !m.statusError && <p role="status">{tr('Checking AI availability…')}</p>}
    {m.configured === false && <p className="info-strip">{tr('AI is not configured. You can still add expenses manually.')}</p>}
    {m.statusError && <div><p role="alert">{tr(m.statusError)}</p><button className="secondary-button" onClick={m.retryStatus}>{tr('Try again')}</button></div>}
    <form onSubmit={m.parse} className="workspace-form"><label htmlFor="ai-quick-text">{tr('Quick expense entry')}</label><textarea id="ai-quick-text" required maxLength={4000} rows={3} value={m.text} disabled={m.parsing || m.confirming} onChange={event => m.setText(event.target.value)} placeholder={tr('Lunch 80 THB, coffee 60 THB, taxi 120 THB')}/>
      {m.error && !m.draft && <p className="form-error" role="alert">{tr(m.error)}</p>}
      <div className="form-actions"><button className="primary-button" disabled={!m.configured || !m.ready || m.parsing || m.confirming || !m.text.trim()}>{m.parsing ? tr('Preparing draft…') : tr('Parse with AI')}</button>{m.parsing && <button type="button" className="secondary-button" onClick={m.cancelParse}>{tr('Cancel')}</button>}</div>
    </form><p className="page-footnote">{tr('This text is sent to Alibaba Cloud Model Studio. AI does not save expenses automatically.')}</p>
  </section>;
}
