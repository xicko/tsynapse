import { useLayoutEffect, useRef, useState } from 'react';

import { useHeightOfLines } from '../../components/height-of-lines';
import { useTellInsideMoves } from '../../components/reveal';

import { moveHeight, type Moving } from './smooth-field';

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
  if (growsByItself()) return;
  const height = heightOfText(field);
  field.style.height = `${Math.min(height, tallest)}px`;
  field.style.overflowY = height > tallest ? 'auto' : 'hidden';
}

export function useGrowingField(text: string, mostLines?: number, room = Infinity): object {
  const [field, setField] = useState<HTMLTextAreaElement | null>(null);
  const tallest = Math.min(useHeightOfLines(mostLines), room);
  const limited = Number.isFinite(tallest) ? { maxH: tallest } : {};
  const tellAround = useTellInsideMoves();
  const shown = useRef({ text, height: 0 });
  const moving = useRef<Moving>(undefined);

  useLayoutEffect(() => {
    if (!field) return;
    const { text: before, height } = shown.current;
    const from = moving.current?.height() ?? height;
    moving.current?.end();
    moving.current = undefined;
    fit(field, tallest);
    shown.current = { text, height: field.offsetHeight };
    if (from === 0 || text === before) return;
    moving.current = moveHeight(field, from, () => {
      moving.current = undefined;
    });
    if (moving.current) tellAround();
  }, [field, tallest, text, tellAround]);

  useLayoutEffect(() => {
    if (!field) return undefined;
    let width = field.offsetWidth;
    const observer = new ResizeObserver(() => {
      if (moving.current) return;
      if (field.offsetWidth !== width) fit(field, tallest);
      width = field.offsetWidth;
      shown.current.height = field.offsetHeight;
    });
    observer.observe(field);
    return () => observer.disconnect();
  }, [field, tallest]);

  useLayoutEffect(() => () => moving.current?.end(), []);

  return growsByItself()
    ? { ...limited, ref: setField, style: { fieldSizing: 'content' } }
    : { ...limited, ref: setField, rows: 1 };
}
