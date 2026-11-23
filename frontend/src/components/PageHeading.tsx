import { useI18n } from '../features/i18n/I18nProvider';
import type { ReactNode } from 'react';
interface PageHeadingProps {
    title: string;
    rawTitle?: boolean;
    description: string;
    action?: ReactNode;
    phase?: boolean;
    notice?: string;
}
export function PageHeading({ title, rawTitle, description, action, phase, notice = 'Sample workspace. Changes are kept while you navigate and reset when you reload.' }: PageHeadingProps) {
    const { tr } = useI18n();
    return <><div className="dashboard-heading"><div><div className="dashboard-eyebrow">{phase ? tr("PHASE 2 \u00B7 PREVIEW") : tr("YOUR EVERYDAY MONEY COMPANION")}</div><h1>{rawTitle ? title : tr(title)}<span>.</span></h1><p>{tr(description)}</p></div>{action}</div><p className="demo-notice">{tr(notice)}</p></>;
}
