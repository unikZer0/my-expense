interface IconProps {
  name: 'wallet' | 'arrow' | 'sparkle' | 'lock' | 'coffee' | 'ride' | 'grid' | 'chart' | 'tag' | 'settings' | 'plus' | 'search' | 'close' | 'logout' | 'calendar' | 'menu';
  size?: number;
}

const paths: Record<IconProps['name'], string> = {
  menu: 'M4 6h16M4 12h16M4 18h16',
  grid: 'M3 3h7v7H3V3Zm11 0h7v7h-7V3ZM3 14h7v7H3v-7Zm11 0h7v7h-7v-7Z',
  chart: 'M4 3v18h17M9 16v-4m5 4V8m5 8V5',
  tag: 'M3 3h8l10 10-8 8L3 11V3Zm4 4h.01',
  settings: 'M4 6h16M4 12h16M4 18h16M8 3v6m8 0v6m-6 0v6',
  plus: 'M12 5v14M5 12h14',
  search: 'M21 21l-5-5M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Z',
  close: 'm6 6 12 12M6 18 18 6',
  logout: 'M9 3H4v18h5m4-15 6 6-6 6m-5-6h11',
  calendar: 'M3 5h18v16H3V5Zm4-3v6m10-6v6M3 11h18',
  wallet: 'M20 8V5a2 2 0 0 0-2-2H6a3 3 0 0 0 0 6h14v11H6a3 3 0 0 1-3-3V6m17 6h-5v5h5m-3-2.5h.01',
  arrow: 'M5 12h14m-6-6 6 6-6 6',
  sparkle: 'm12 3 2.5 6.5L21 12l-6.5 2.5L12 21l-2.5-6.5L3 12l6.5-2.5L12 3Z',
  lock: 'M7 10V7a5 5 0 0 1 10 0v3M5 10h14v11H5V10Zm7 5v2',
  coffee: 'M4 8h12v8a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V8Zm12 1h2a3 3 0 0 1 0 6h-2M7 3v2m5-2v2',
  ride: 'm5 7 2-4h10l2 4M3 8h18v10H3V8Zm2 10v3m14-3v3M6 12h2m8 0h2',
};

export function Icon({ name, size = 20 }: IconProps) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={paths[name]} /></svg>;
}
