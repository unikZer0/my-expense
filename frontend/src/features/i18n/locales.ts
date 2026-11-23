export const supportedLanguages = ['en', 'th', 'lo'] as const;
export function localeFor(language: string) { return language === 'lo' ? 'lo-LA' : language === 'th' ? 'th-TH' : 'en-TH'; }
export function languageCode(language: string) { return language === 'lo' ? 'lo' : language === 'th' ? 'th' : 'en'; }
