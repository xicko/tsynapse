import { useIsFocused } from 'expo-router';
import { useEffect, useRef } from 'react';
import type { TamaguiElement } from 'tamagui';

import { isCovered, isTyping } from '@/keyboard/free-keys';

import { showNothing } from './shown-item';

type Panes = { readonly list: HTMLElement; readonly details: HTMLElement | undefined };

const usesArrows = '[role=radiogroup]';
const usesEnter = 'button, a[href], [role=button], [role=switch], [role=checkbox]';

let inFront: Panes | undefined;

const rowsIn = (list: HTMLElement) =>
  Array.from(list.querySelectorAll<HTMLElement>('[aria-current]'));
const isShown = (row: HTMLElement) => row.getAttribute('aria-current') === 'true';

function neighborOf(rows: readonly HTMLElement[], step: 1 | -1): HTMLElement | undefined {
  const place = rows.findIndex(isShown);
  if (place === -1) return step === 1 ? rows[0] : rows.at(-1);
  return rows[place + step];
}

function move(list: HTMLElement, step: 1 | -1): void {
  const row = neighborOf(rowsIn(list), step);
  if (!row) return;
  row.click();
  if (list.contains(document.activeElement)) row.focus();
}

function goInto(details: HTMLElement): void {
  (details.querySelector<HTMLElement>('textarea') ?? details).focus();
}

function goBack({ details }: Panes, row: HTMLElement): void {
  if (details?.contains(document.activeElement)) row.focus();
  else showNothing();
}

function passOn({ key }: KeyboardEvent, row: HTMLElement): void {
  row.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
}

function actionOf(event: KeyboardEvent, panes: Panes): (() => void) | undefined {
  const { key, target } = event;
  const { list, details } = panes;
  const on = target instanceof Element ? target : document.body;
  if (key === 'ArrowDown' || key === 'ArrowUp') {
    if (on.closest(usesArrows)) return undefined;
    return () => move(list, key === 'ArrowDown' ? 1 : -1);
  }
  const row = rowsIn(list).find(isShown);
  if (!row || event.repeat) return undefined;
  if (key === 'Escape') return () => goBack(panes, row);
  if (key === 'Enter' && details && (on === row || !on.closest(usesEnter))) {
    return () => goInto(details);
  }
  if ((key === 'Delete' || key === 'Backspace') && on === document.body) {
    return () => passOn(event, row);
  }
  return undefined;
}

function follow(event: KeyboardEvent): void {
  const { altKey, ctrlKey, metaKey, shiftKey, defaultPrevented, target } = event;
  if (!inFront || altKey || ctrlKey || metaKey || shiftKey || defaultPrevented) return;
  if (isTyping(target) || isCovered()) return;
  const action = actionOf(event, inFront);
  if (!action) return;
  event.preventDefault();
  action();
}

export function rememberNeighbor(): () => boolean {
  const rows = inFront ? rowsIn(inFront.list) : [];
  const row = neighborOf(rows, 1) ?? neighborOf(rows, -1);
  return () => {
    if (!row?.isConnected) return false;
    row.click();
    return true;
  };
}

const elementIn = (current: TamaguiElement | null) =>
  current instanceof HTMLElement ? current : undefined;

export function useListKeys(enabled: boolean, shown: string | undefined) {
  const listRef = useRef<TamaguiElement>(null);
  const detailsRef = useRef<TamaguiElement>(null);
  const listens = useIsFocused() && enabled;

  useEffect(() => {
    const list = elementIn(listRef.current);
    if (!listens || !list) return undefined;
    const panes = { list, details: elementIn(detailsRef.current) };
    inFront = panes;
    window.addEventListener('keydown', follow);
    return () => {
      window.removeEventListener('keydown', follow);
      if (inFront === panes) inFront = undefined;
    };
  }, [listens]);

  useEffect(() => {
    if (listens && shown) {
      inFront?.list.querySelector('[aria-current=true]')?.scrollIntoView({ block: 'nearest' });
    }
  }, [listens, shown]);

  return {
    list: { ref: listRef },
    details: { ref: detailsRef, tabIndex: -1, outlineWidth: 0 },
  };
}
