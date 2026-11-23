import { useState, type KeyboardEvent } from 'react';

export interface SpendingCategory { name: string; value: number; color: string; displayAmount?: string; }
function point(angle: number, radius: number) {
  const radians = (angle - 90) * Math.PI / 180;
  return [120 + radius * Math.cos(radians), 120 + radius * Math.sin(radians)].join(' ');
}
function segmentPath(start: number, size: number) {
  const end = start + Math.min(size, 359.9999);
  const large = size > 180 ? 1 : 0;
  return `M ${point(start, 108)} A 108 108 0 ${large} 1 ${point(end, 108)} L ${point(end, 78)} A 78 78 0 ${large} 0 ${point(start, 78)} Z`;
}
export function useSpendingDonut(categories: SpendingCategory[], total: number) {
  const [hovered, setHovered] = useState<string | null>(null);
  const [focused, setFocused] = useState<string | null>(null);
  const [pinned, setPinned] = useState<string | null>(null);
  let angle = 0;
  const segments = categories.filter(category => category.value > 0 && total > 0).map(category => {
    const size = category.value / total * 360;
    const segment = { ...category, percent: Math.round(category.value / total * 100), path: segmentPath(angle, size) };
    angle += size; return segment;
  });
  const active = segments.find(segment => segment.name === (hovered ?? focused ?? pinned));
  const top = [...segments].sort((a, b) => b.value - a.value)[0];
  const toggle = (name: string) => setPinned(current => current === name ? null : name);
  function onKeyDown(event: KeyboardEvent<SVGPathElement>, name: string) {
    if (event.key === 'Enter' || event.key === ' ') { event.preventDefault(); toggle(name); }
    if (event.key === 'Escape') { setHovered(null); setFocused(null); setPinned(null); }
  }
  return { segments, active, top, setHovered, setFocused, toggle, onKeyDown };
}
