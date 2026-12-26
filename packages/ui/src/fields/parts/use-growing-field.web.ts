import { useLayoutEffect, useState } from 'react';
import { useWindowDimensions } from 'react-native';

import { useShowsDialogs } from '../../components/dialog-window';

const shareOfWideWindow = 0.4;

const growsByItself = () => typeof CSS !== 'undefined' && CSS.supports('field-sizing', 'content');

function heightOfText(field: HTMLTextAreaElement): number {
  const borders = field.offsetHeight - field.clientHeight;
  const frame = field.parentElement ?? field;
  const { minHeight } = frame.style;
  frame.style.minHeight = `${frame.offsetHeight}px`;
  field.style.height = 'auto';
  const height = field.scrollHeight + borders;
  frame.style.minHeight = minHeight;
  return height;
}

function fit(field: HTMLTextAreaElement, tallest: number): void {
  const height = heightOfText(field);
  field.style.height = `${Math.min(height, tallest)}px`;
  field.style.overflowY = height > tallest ? 'auto' : 'hidden';
}

function useTallest(limit = Infinity, room: number): number {
  const { height } = useWindowDimensions();
  const wide = useShowsDialogs();
  const wanted = wide ? Math.max(limit, Math.round(height * shareOfWideWindow)) : limit;
  return Math.min(wanted, room);
}

export function useGrowingField(text: string, limit?: number, room = Infinity): object {
  const [field, setField] = useState<HTMLTextAreaElement | null>(null);
  const tallest = useTallest(limit, room);
  const limited = Number.isFinite(tallest) ? { maxH: tallest } : {};
  const measured = growsByItself() ? null : field;

  useLayoutEffect(() => {
    if (measured) fit(measured, tallest);
  }, [measured, tallest, text]);

  useLayoutEffect(() => {
    if (!measured) return;
    let width = measured.offsetWidth;
    const observer = new ResizeObserver(() => {
      if (measured.offsetWidth === width) return;
      width = measured.offsetWidth;
      fit(measured, tallest);
    });
    observer.observe(measured);
    return () => observer.disconnect();
  }, [measured, tallest]);

  return growsByItself()
    ? { ...limited, style: { fieldSizing: 'content' } }
    : { ...limited, ref: setField, rows: 1 };
}
