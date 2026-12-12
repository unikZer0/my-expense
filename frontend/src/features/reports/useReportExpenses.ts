import { useEffect, useState } from 'react';
import { authRequest } from '../auth/authClient';
import type { SavedExpense } from '../expenses/useExpensesModel';
import type { SavedReport } from './useReportsModel';

interface ReportExpenseList { items: SavedExpense[]; total: number; page: number; limit: number; }
export function useReportExpenses(userID: string | undefined, report: SavedReport) {
  const [page,setPage] = useState(1);
  const [list,setList] = useState<ReportExpenseList | null>(null);
  const [loading,setLoading] = useState(true);
  const [error,setError] = useState('');
  const [revision,setRevision] = useState(0);
  useEffect(() => {
    if (!userID) {setList(null);return;}
    let active = true;
    const controller = new AbortController();
    setLoading(true);setError('');setList(null);
    const query = new URLSearchParams({start_date:report.start_date,end_date:report.end_date,currency:report.currency,page:String(page),limit:'20',sort_by:'date',sort_order:'DESC'});
    if (report.conversion?.enabled) query.delete('currency');
    if (report.category_id) query.set('category_id',report.category_id);
    authRequest<ReportExpenseList>(`/expenses?${query}`,{signal:controller.signal})
      .then(result => {if (!active) return; const lastPage = Math.max(1,Math.ceil(result.total/result.limit)); if (page>lastPage) setPage(lastPage); else setList(result);})
      .catch(err => {if(active)setError(err instanceof Error ? err.message : 'Expenses are temporarily unavailable. Please try again.');})
      .finally(() => {if(active)setLoading(false);});
    return () => {active=false;controller.abort();};
  },[userID,report,page,revision]);
  return {list,loading,error,page,setPage,pageCount:Math.max(1,Math.ceil((list?.total ?? 0)/(list?.limit ?? 20))),reload:() => setRevision(value => value+1)};
}