import { useI18n } from '../features/i18n/I18nProvider';
import { useLayoutEffect, useRef, type ReactNode } from 'react';
import { Icon } from './Icon';
interface ModalProps {
    title: string;
    onClose: () => void;
    children: ReactNode;
    className?: string;
}
function useModal(onClose: () => void) {
    const ref = useRef<HTMLDialogElement>(null);
    useLayoutEffect(() => {
        const dialog = ref.current;
        const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        dialog?.showModal();
        return () => {
            dialog?.close();
            document.body.style.overflow = previousOverflow;
            if (previous?.isConnected)
                previous.focus({ preventScroll: true });
        };
    }, []);
    return { ref, onCancel: (event: React.SyntheticEvent) => { event.preventDefault(); onClose(); } };
}
export function Modal({ title, onClose, children, className = '' }: ModalProps) {
    const { tr } = useI18n();
    const model = useModal(onClose);
    return <dialog ref={model.ref} onCancel={model.onCancel} className={`expense-modal ${className}`} aria-labelledby="modal-title">
    <header><h2 id="modal-title">{tr(title)}</h2><button className="icon-button" onClick={onClose} aria-label={tr("Close dialog")}><Icon name="close"/></button></header>
    {children}
  </dialog>;
}
