import { localeFor } from '../i18n/locales';
// Keep every decimal digit: converting the whole amount to Number loses precision for large values.
export function formatExpenseAmount(amount: string, currency: string, language: string) {
  const [whole, rawFraction = ''] = amount.split('.');
  const fraction = rawFraction.replace(/0+$/, '');
  const locale = localeFor(language);
  const minimum = new Intl.NumberFormat(locale, {style: 'currency', currency}).resolvedOptions().minimumFractionDigits ?? 0;
  const digits = Math.max(minimum, fraction.length);
  return new Intl.NumberFormat(locale, {style: 'currency',currency,minimumFractionDigits: digits,maximumFractionDigits: digits}).formatToParts(whole === '-0' ? -0 : BigInt(whole)).map(part => part.type === 'fraction' ? fraction.padEnd(digits, '0') : part.value).join('');
}
