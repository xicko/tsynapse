import { useEffect } from 'react';
import { create } from 'zustand';

import { useDraftStore } from './draft-store';

type Caret = { readonly start: number; readonly end: number };
type CaretState = { readonly placed: Readonly<Record<string, Caret>> };

const last = new Map<string, number>();

const useCaretStore = create<CaretState>(() => ({ placed: {} }));

export function rememberCaret(draft: string, at: number): void {
  last.set(draft, at);
}

export function forgetCaret(draft: string): void {
  last.delete(draft);
}

export function placeCaret(draft: string, at: number): void {
  rememberCaret(draft, at);
  useCaretStore.setState(({ placed }) => ({
    placed: { ...placed, [draft]: { start: at, end: at } },
  }));
}

function release(draft: string): void {
  useCaretStore.setState(({ placed: { [draft]: _, ...placed } }) => ({ placed }));
}

export function usePlacedCaret(draft: string): Caret | undefined {
  const placed = useCaretStore((state) => state.placed[draft]);
  useEffect(() => {
    if (!placed) return undefined;
    const timer = setTimeout(() => release(draft), 0);
    return () => clearTimeout(timer);
  }, [draft, placed]);
  return placed;
}

export function addAtCaret(draft: string, words: string): void {
  const { texts, write } = useDraftStore.getState();
  const text = texts[draft] ?? '';
  const at = Math.min(last.get(draft) ?? text.length, text.length);
  const before = text.slice(0, at);
  const after = text.slice(at);
  const added = `${/\S$/.test(before) ? ' ' : ''}${words}`;
  const gap = /^[^\s.,;:!?)]/.test(after) ? ' ' : '';
  write(draft, before + added + gap + after);
  placeCaret(draft, before.length + added.length);
}
