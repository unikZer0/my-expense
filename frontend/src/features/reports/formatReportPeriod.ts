import type { ReportRow } from './useReportsModel';
export function formatReportPeriod(row: ReportRow, period: string, locale: string) {
  const start = new Date(`${row.start_date}T00:00:00Z`), end = new Date(`${row.end_date}T00:00:00Z`);
  const date = new Intl.DateTimeFormat(locale,{year:'numeric',month:'short',day:'numeric',calendar:'gregory',timeZone:'UTC'});
  if(period === 'monthly')return new Intl.DateTimeFormat(locale,{year:'numeric',month:'long',calendar:'gregory',timeZone:'UTC'}).format(start);
  if(period === 'daily')return date.format(start);
  return `${date.format(start)} – ${date.format(end)}`;
}
