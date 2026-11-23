import { useI18n } from '../features/i18n/I18nProvider';
import { useAvatarModel } from '../features/user/useAvatarModel';
interface UserAvatarProps {
    name: string;
    url: string;
    className?: string;
}
export function UserAvatar({ name, url, className = '' }: UserAvatarProps) {
    const { tr } = useI18n();
    const avatar = useAvatarModel(url);
    return <span className={`user-avatar ${className}`} role="img" aria-label={tr("{0}'s avatar", { "0": name })}>{avatar.source ? <img src={avatar.source} alt="" referrerPolicy="no-referrer" onError={avatar.onError}/> : name.trim().slice(0, 1).toUpperCase() || tr("U")}</span>;
}
