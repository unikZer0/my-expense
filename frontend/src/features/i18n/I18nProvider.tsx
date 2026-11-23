import { createContext, useContext, useEffect, useMemo, type ReactNode } from 'react';
import { translate } from './translations';
import { languageCode, localeFor } from './locales';

interface SampleExpense { description: string; isSample?: boolean; }
interface SamplePlan { name: string; isSample?: boolean; }
const systemCategories = new Set(['Food', 'Food & drinks', 'Transport', 'Shopping', 'Bills', 'Other']);

function createI18n(language: string) {
  const locale = localeFor(language);
  const tr = (source: string | undefined | null, values: Record<string, string | number | undefined> = {}) => translate(source ?? '', language, values);
  const formatDate = (value: string) => new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric', calendar: 'gregory', timeZone: 'UTC' }).format(new Date(`${value}T00:00:00Z`));
  const money = (value: number, currency = 'THB') => new Intl.NumberFormat(locale, { style: 'currency', currency }).format(value / 100);
  const categoryLabel = (value: string | undefined) => value && systemCategories.has(value) ? tr(value) : value ?? '';
  const expenseDescription = (value: SampleExpense) => value.isSample ? tr(value.description) : value.description;
  const planName = (value: SamplePlan) => value.isSample ? tr(value.name) : value.name;
  const periodLabel = (value: string) => {
    if (value.startsWith('Week of ')) return tr('Week of {0}', { 0: formatDate(value.slice(8)) });
    if (/^\d{4}-\d{2}$/.test(value)) return new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric', calendar: 'gregory', timeZone: 'UTC' }).format(new Date(`${value}-01T00:00:00Z`));
    if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return formatDate(value);
    return tr(value);
  };
  return { language, locale, tr, money, formatDate, categoryLabel, expenseDescription, planName, periodLabel };
}
const I18nContext = createContext(createI18n('en'));
interface I18nProviderProps { language: string; children: ReactNode; }
export function I18nProvider({ language, children }: I18nProviderProps) {
  const value = useMemo(() => createI18n(language), [language]);
  useEffect(() => { document.documentElement.lang = languageCode(language); }, [language]);
  return <I18nContext.Provider value={value}><div className="i18n-root" lang={languageCode(language)}>{children}</div></I18nContext.Provider>;
}
export function useI18n() { return useContext(I18nContext); }
