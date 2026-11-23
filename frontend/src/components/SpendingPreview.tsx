import { useI18n } from '../features/i18n/I18nProvider';
import { Icon } from './Icon';
interface SpendingPreviewProps {
    className?: string;
}
export function SpendingPreview({ className = '' }: SpendingPreviewProps) {
    const { tr } = useI18n();
    return <div className={`spending-preview ${className}`} aria-label={tr("Illustrative expense overview with sample data")}>
    <div className="preview-heading"><span>{tr("This month")}</span><span className="preview-currency">{tr("THB \u2304")}</span></div>
    <div className="preview-total">฿12,480<span>.00</span></div>
    <div className="preview-caption">{tr("A little clarity goes a long way.")}</div>
    <div className="chart" aria-hidden="true">
      {[34, 51, 40, 69, 46, 84, 58, 73, 52, 95, 66, 81].map((height, index) => <div key={index} style={{ height: `${height}%` }} className={index === 9 ? 'bar-highlight' : ''}/>)}
    </div>
    <div className="chart-labels" aria-hidden="true"><span>{tr("01 Nov")}</span><span>{tr("15 Nov")}</span><span>{tr("30 Nov")}</span></div>
    <div className="preview-divider"/>
    <div className="transaction"><span className="transaction-icon coffee"><Icon name="coffee"/></span><div><strong>{tr("Your daily coffee")}</strong><small>{tr("Food & drinks")}</small></div><b>฿60.00</b></div>
    <div className="transaction"><span className="transaction-icon ride"><Icon name="ride"/></span><div><strong>{tr("A ride home")}</strong><small>{tr("Transport")}</small></div><b>฿120.00</b></div>
    <div className="sample-label">{tr("A glimpse of your future dashboard \u00B7 Sample data")}</div>
  </div>;
}
