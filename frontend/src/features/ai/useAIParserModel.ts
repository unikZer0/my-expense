import { useEffect, useRef, useState, type FormEvent } from 'react';
import { AuthError, authRequest } from '../auth/authClient';

interface ParsedExpense { description: string | null; amount: string | null; currency: string | null; category_id: string | null; expense_date: string | null; notes: string; unresolved_fields: string[]; }
interface DraftResponse { draft_id: string; expenses: ParsedExpense[]; expires_at: string; timezone: string; requires_confirmation: boolean; }
interface ReviewExpense { key: string; description: string; amount: string; currency: string; category_id: string; expense_date: string; notes: string; }
interface ReviewDraft { id: string; rows: ReviewExpense[]; expiresAt: string; timezone: string; }
const pendingDraftKey = 'myexpense-line-draft';
function pendingLineDraft() {
 const incoming = location.pathname === '/expenses' ? new URLSearchParams(location.search).get('draft') : null;
 const id = incoming || sessionStorage.getItem(pendingDraftKey);
 if(id && /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id)){if(incoming)sessionStorage.setItem(pendingDraftKey,id);return id;}
 return null;
}
function reviewDraft(response:DraftResponse):ReviewDraft{return {id:response.draft_id,expiresAt:response.expires_at,timezone:response.timezone,rows:response.expenses.map(expense=>({key:crypto.randomUUID(),description:expense.description??'',amount:expense.amount??'',currency:expense.currency??'',category_id:expense.category_id??'',expense_date:expense.expense_date??'',notes:expense.notes??''}))};}
const messageFor = (err: unknown) => err instanceof Error ? err.message : 'AI provider is temporarily unavailable. Please try again.';

export function useAIParserModel(userID: string | undefined, ready: boolean, notify: (message: string) => void, refreshExpenses: () => void, navigate: (path: string) => void) {
  const [pendingDraftID,setPendingDraftID] = useState(pendingLineDraft);
  const [expiredMessage,setExpiredMessage] = useState('This AI draft has expired. Parse your message again.');
  const [text, setText] = useState('');
  const [draft, setDraft] = useState<ReviewDraft | null>(null);
  const [configured, setConfigured] = useState<boolean | null>(null);
  const [statusError, setStatusError] = useState('');
  const [error, setError] = useState('');
  const [parsing, setParsing] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [serverExpired,setServerExpired] = useState(false);
  const [now, setNow] = useState(Date.now());
  const [retry, setRetry] = useState(0);
  const identity = useRef(0);
  const request = useRef<AbortController | null>(null);
  useEffect(() => {
    ++identity.current;request.current?.abort();setText('');setDraft(null);setError('');setParsing(false);setConfirming(false);setServerExpired(false);
    return () => {++identity.current;request.current?.abort();};
  }, [userID]);
  useEffect(() => {
    let active = true;const controller = new AbortController();setStatusError('');setConfigured(null);
    if(userID)authRequest<{configured:boolean}>('/ai/status',{signal:controller.signal}).then(status => {if(active)setConfigured(status.configured);}).catch(err => {if(active)setStatusError(messageFor(err));});
    return () => {active=false;controller.abort();};
  }, [userID,retry]);
  useEffect(()=>{
    if(!userID||!ready||!pendingDraftID)return;
    let active=true;const controller=new AbortController();const current=identity.current;request.current=controller;setParsing(true);setError('');
    authRequest<DraftResponse>('/ai/drafts/'+encodeURIComponent(pendingDraftID),{signal:controller.signal}).then(response=>{if(active&&current===identity.current){setServerExpired(false);setExpiredMessage('This AI draft has expired. Parse your message again.');setNow(Date.now());setDraft(reviewDraft(response));}}).catch(err=>{if(active&&current===identity.current)setError(messageFor(err));}).finally(()=>{if(active&&current===identity.current){setParsing(false);setPendingDraftID(null);sessionStorage.removeItem(pendingDraftKey);const params=new URLSearchParams(location.search);if(params.has('draft')){params.delete('draft');history.replaceState(null,'',location.pathname+(params.size?'?'+params.toString():'')+location.hash);}}});
    return()=>{active=false;controller.abort();};
  },[userID,ready,pendingDraftID]);
  useEffect(() => {if(!draft)return;setNow(Date.now());const timer = window.setInterval(() => setNow(Date.now()),1000);return () => clearInterval(timer);}, [draft?.expiresAt]);
  const expired = serverExpired || (!!draft && now >= new Date(draft.expiresAt).getTime());
  async function parse(event: FormEvent) {
    event.preventDefault();if(!userID || !ready || !configured || parsing || confirming || !text.trim())return;
    const current = identity.current;const controller = new AbortController();request.current = controller;setParsing(true);setError('');
    try {
      const response = await authRequest<DraftResponse>('/ai/parse',{method:'POST',body:JSON.stringify({message:text,source:'web'}),signal:controller.signal});
      if(current !== identity.current || request.current !== controller || controller.signal.aborted)return;
      setServerExpired(false);setExpiredMessage('This AI draft has expired. Parse your message again.');setNow(Date.now());setDraft(reviewDraft(response));
    } catch(err) {if(current === identity.current && request.current === controller && !controller.signal.aborted)setError(messageFor(err));}
    finally {if(current === identity.current && request.current === controller)setParsing(false);}
  }
  function cancelParse() {request.current?.abort();request.current=null;setParsing(false);}
  async function confirm(event: FormEvent) {
    event.preventDefault();if(!userID || !draft || !ready || expired || confirming || parsing)return;
    const current = identity.current;setConfirming(true);setError('');const controller = new AbortController();request.current = controller;
    try {
      await authRequest('/ai/confirm',{method:'POST',body:JSON.stringify({draft_id:draft.id,expenses:draft.rows.map(({key,...expense}) => expense)}),signal:controller.signal});
      if(current !== identity.current)return;
      setDraft(null);setText('');refreshExpenses();navigate('/expenses');notify('Reviewed AI expenses saved to your account.');
    } catch(err) {if(current === identity.current){if(err instanceof AuthError && err.status === 409 && err.message === 'This AI draft was already confirmed. Refresh your expenses.'){setDraft(null);setText('');refreshExpenses();navigate('/expenses');notify(err.message);}else if(err instanceof AuthError && err.status === 410){setServerExpired(true);setExpiredMessage(err.message);setError('');}else setError(messageFor(err));}}
    finally {if(current === identity.current)setConfirming(false);}
  }
  return {expiredMessage,text,setText,draft,configured,statusError,error,parsing,confirming,expired,ready,parse,confirm,cancelParse,retryStatus:() => setRetry(value => value+1),close:() => {if(!confirming){setDraft(null);setError('');}},update:(key:string,field:keyof Omit<ReviewExpense,'key'>,value:string) => setDraft(current => current ? {...current,rows:current.rows.map(row => row.key === key ? {...row,[field]:value} : row)} : null),remove:(key:string) => setDraft(current => current && current.rows.length>1 ? {...current,rows:current.rows.filter(row => row.key !== key)} : current),missing:(row:ReviewExpense) => ['description','amount','currency','category_id','expense_date'].filter(field => !row[field as keyof ReviewExpense])};
}
export type AIParserModel = ReturnType<typeof useAIParserModel>;
