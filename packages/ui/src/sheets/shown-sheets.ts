import {
  createContext,
  use,
  useCallback,
  useLayoutEffect,
  useSyncExternalStore,
  type ElementType,
} from 'react';

import { isLate } from './late-sheet';

export type SheetComponents = Readonly<Record<string, ElementType>>;

export type ShownSheet = {
  readonly key: number;
  readonly id: string;
  readonly payload: unknown;
  readonly answer: unknown;
  readonly isClosing: boolean;
  readonly left: Promise<unknown>;
  readonly tell: (answer: unknown) => void;
};

const listeners = new Set<() => void>();
const frames = new Map<number, number>();
let known: SheetComponents = {};
let shown: readonly ShownSheet[] = [];
let shownSoFar = 0;

function change(next: readonly ShownSheet[]): void {
  shown = next;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function leave(key: number): void {
  const sheet = shown.find((one) => one.key === key);
  if (!sheet) return;
  change(shown.filter((one) => one !== sheet));
  sheet.tell(sheet.answer);
}

function replace(sheet: ShownSheet, changed: Partial<ShownSheet>): void {
  change(shown.map((one) => (one === sheet ? { ...sheet, ...changed } : one)));
}

export function bringSheet(id: string): Promise<unknown> | undefined {
  const sheet = known[id];
  return sheet && isLate(sheet) ? sheet.load() : undefined;
}

export function showSheet(id: string, payload: unknown): Promise<unknown> {
  if (!known[id]) return Promise.resolve(undefined);
  const open = shown.find((one) => one.id === id && !one.isClosing);
  if (open) {
    replace(open, { payload });
    return open.left;
  }
  let tell: (answer: unknown) => void = () => undefined;
  const left = new Promise<unknown>((resolve) => {
    tell = resolve;
  });
  shownSoFar += 1;
  const sheet = { key: shownSoFar, id, payload, answer: undefined, isClosing: false, left, tell };
  change([...shown, sheet]);
  return left;
}

export function hideSheet(id: string, answer: unknown): Promise<unknown> {
  const sheet = shown.findLast((one) => one.id === id);
  if (!sheet) return Promise.resolve(undefined);
  if (!sheet.isClosing) replace(sheet, { answer, isClosing: true });
  if (!frames.has(sheet.key)) leave(sheet.key);
  return sheet.left;
}

export function framedSheets(): readonly ShownSheet[] {
  return shown.filter(({ key, isClosing }) => frames.has(key) && !isClosing);
}

export function letSheetsOpen(components: SheetComponents): () => void {
  known = components;
  return () => {
    known = {};
    for (const { key } of shown) leave(key);
  };
}

export function useShownSheets(): readonly ShownSheet[] {
  return useSyncExternalStore(
    subscribe,
    () => shown,
    () => shown,
  );
}

export const SheetAround = createContext<ShownSheet | undefined>(undefined);

function framed(key: number): () => void {
  frames.set(key, (frames.get(key) ?? 0) + 1);
  return () => {
    const others = (frames.get(key) ?? 1) - 1;
    if (others > 0) {
      frames.set(key, others);
      return;
    }
    frames.delete(key);
    queueMicrotask(() => {
      if (!frames.has(key)) leave(key);
    });
  };
}

export function useSheetAround() {
  const sheet = use(SheetAround);
  if (!sheet) throw new Error('A sheet is drawn only after SheetManager.show.');
  const { key, isClosing } = sheet;
  useLayoutEffect(() => framed(key), [key]);
  const leaveNow = useCallback(() => leave(key), [key]);
  return { isClosing, leave: leaveNow };
}
