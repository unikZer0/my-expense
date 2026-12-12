import { useEffect, useState, type FormEvent } from 'react';
import { authRequest } from '../auth/authClient';
import type { UserSettings } from '../settings/useSettingsModel';

interface ReportFilters { period: string; start_date: string; end_date: string; currency: string; category_id: string; convert: boolean; }
export interface ReportRow { start_date: string; end_date: string; total: string; count: number; average: string; partial: boolean; }
export interface SavedReport { conversion?: {enabled: boolean; amounts: Record<string,string>; rates: {date: string; from: string; to: string; rate: string; source: string}[]}; period: string; start_date: string; end_date: string; currency: string; timezone: string; category_id: string | null; total: string; count: number; average: string; rows: ReportRow[]; categories: {category_id: string; name: string; available: boolean; total: string; count: number; percentage: string}[]; }
function defaults(settings: UserSettings): ReportFilters {
  let date: string;
  try {date = new Intl.DateTimeFormat('en-CA',{timeZone:settings.timezone,year:'numeric',month:'2-digit',day:'2-digit'}).format(new Date());}
  catch {date = new Date().toISOString().slice(0,10);}
  return {period:'monthly',start_date:date.slice(0,7)+'-01',end_date:date,currency:settings.currency,category_id:'',convert:true};
}
export function useReportsModel(userID: string | undefined, path: string, settings: UserSettings, ready: boolean) {
  const [filters,setFilters] = useState(() => defaults(settings));
  const [reportYear,setReportYear] = useState(() => defaults(settings).start_date.slice(0,4));
  const [applied,setApplied] = useState<ReportFilters | null>(null);
  const [initialized,setInitialized] = useState('');
  const [data,setData] = useState<SavedReport | null>(null);
  const [loading,setLoading] = useState(false);
  const [error,setError] = useState('');
  const [filterError,setFilterError] = useState('');
  const [retry,setRetry] = useState(0);
  const signature = `${userID ?? ''}:${settings.currency}:${settings.timezone}`;
  useEffect(() => {
    if (!userID) {setApplied(null);setData(null);setInitialized('');setError('');setFilterError('');return;}
    if (ready && initialized !== signature) {const next = defaults(settings);setFilters(next);setReportYear(next.start_date.slice(0,4));setApplied(next);setData(null);setError('');setFilterError('');setInitialized(signature);}
  },[userID,ready,signature,initialized]);
  useEffect(() => {
    if(!userID || path !== '/reports' || !ready || !applied || initialized !== signature)return;
    let active = true;const controller = new AbortController();setLoading(true);setError('');
    const params = new URLSearchParams({start_date:applied.start_date,end_date:applied.end_date,currency:applied.currency});params.set('convert',String(applied.convert));if(applied.category_id)params.set('category_id',applied.category_id);
    authRequest<SavedReport>(`/reports/${applied.period === 'yearly' ? 'monthly' : applied.period}?${params}`,{signal:controller.signal})
      .then(report => {if(active)setData(report);})
      .catch(err => {if(active)setError(err instanceof Error ? err.message : 'Reports are temporarily unavailable. Please try again.');})
      .finally(() => {if(active)setLoading(false);});
    return () => {active=false;controller.abort();};
  },[userID,path,ready,applied,retry,initialized,signature]);
  function selectPeriod(period: string) {
    setFilterError('');
    const year = filters.start_date.slice(0,4);
    setReportYear(year);
    setFilters(current => period === 'yearly'
      ? {...current,period,start_date:`${year}-01-01`,end_date:`${year}-12-31`}
      : {...current,period});
  }
  function selectYear(year: string) {
    setReportYear(year);
    if (/^\d{4}$/.test(year) && Number(year) >= 1900 && Number(year) <= 2100) {
      setFilters(current => ({...current,start_date:`${year}-01-01`,end_date:`${year}-12-31`}));
      setFilterError('');
    }
  }
  function apply(event: FormEvent) {event.preventDefault();setFilterError('');if(filters.period === 'yearly' && (!/^\d{4}$/.test(reportYear) || Number(reportYear)<1900 || Number(reportYear)>2100)){setFilterError('Choose a year from 1900 to 2100.');return;}if(filters.start_date>filters.end_date){setFilterError('End date must follow start date.');return;}setApplied({...filters});}
  return {filters,setFilters,reportYear,selectPeriod,selectYear,data,loading,error,filterError,ready,apply,reload:() => setRetry(value => value+1)};
}
