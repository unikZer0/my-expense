import { useId } from 'react';
import { useI18n } from '../features/i18n/I18nProvider';
import { useSpendingDonut, type SpendingCategory } from '../features/dashboard/useSpendingDonut';

interface SpendingDonutProps { categories: SpendingCategory[]; total: number; currency?: string; }
export function SpendingDonut({ categories, total, currency='THB' }: SpendingDonutProps) {
  const { tr, money, categoryLabel } = useI18n();
  const model = useSpendingDonut(categories, total);
  const tooltipId = useId();
  return <div className="spending-donut-widget">
    <div className="spending-donut-chart">
      <svg viewBox="0 0 240 240" role="group" aria-label={tr('Spending by category')}>
        <circle cx="120" cy="120" r="93" fill="none" stroke="#edf0e7" strokeWidth="30"/>
        {model.segments.map(segment => <path key={segment.name} d={segment.path} fill={segment.color} role="button" tabIndex={0}
          className={model.active?.name === segment.name ? 'donut-slice donut-slice-active' : 'donut-slice'}
          aria-label={tr('{0}: {1} ({2}%)', {0: categoryLabel(segment.name), 1: segment.displayAmount ?? money(segment.value,currency), 2: segment.percent})}
          aria-describedby={model.active?.name === segment.name ? tooltipId : undefined}
          onMouseEnter={() => model.setHovered(segment.name)} onMouseLeave={() => model.setHovered(null)}
          onFocus={() => model.setFocused(segment.name)} onBlur={() => model.setFocused(null)}
          onClick={() => model.toggle(segment.name)} onKeyDown={event => model.onKeyDown(event, segment.name)}/>) }
      </svg>
      <div className="spending-donut-center" aria-hidden="true"><span>{model.active ? tr('Spending') : tr('Top category')}</span><strong>{categoryLabel((model.active ?? model.top)?.name) || tr('No expenses')}</strong>{model.active && <b>{model.active.percent}%</b>}</div>
    </div>
    <div className={`spending-donut-details ${model.active ? 'is-active' : ''}`}>
      {model.active ? <div role="tooltip" id={tooltipId}><strong><i style={{ background: model.active.color }}/>{categoryLabel(model.active.name)}</strong><span>{model.active.displayAmount ?? money(model.active.value,currency)} · {model.active.percent}%</span></div> : <span>{total ? tr('Hover or tap a slice to see details') : tr('No expenses')}</span>}
    </div>
  </div>;
}
