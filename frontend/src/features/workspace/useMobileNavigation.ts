import { useEffect, useState } from 'react';

export function useMobileNavigation(path: string) {
  const [isOpen, setIsOpen] = useState(false);
  useEffect(() => { setIsOpen(false); }, [path]);
  useEffect(() => {
    const query = window.matchMedia('(min-width: 761px)');
    const closeOnDesktop = () => { if (query.matches) setIsOpen(false); };
    query.addEventListener('change', closeOnDesktop);
    return () => query.removeEventListener('change', closeOnDesktop);
  }, []);
  return { isOpen, open: () => setIsOpen(true), close: () => setIsOpen(false) };
}
