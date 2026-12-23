import { useIsFocused } from 'expo-router';
import { useEffect, useRef } from 'react';
import type { TamaguiElement } from 'tamagui';

const usesArrows = 'input, textarea, select, [contenteditable], .xterm, [role=radiogroup]';
const covers = '[aria-modal=true], [role=dialog], [role=menu]';

let listInFront: HTMLElement | undefined;

const rowsIn = (list: HTMLElement) =>
  Array.from(list.querySelectorAll<HTMLElement>('[aria-current]'));
const isShown = (row: HTMLElement) => row.getAttribute('aria-current') === 'true';

function neighborOf(rows: readonly HTMLElement[], step: 1 | -1): HTMLElement | undefined {
  const place = rows.findIndex(isShown);
  if (place === -1) return step === 1 ? rows[0] : rows.at(-1);
  return rows[place + step];
}

function stepOf({ key, altKey, ctrlKey, metaKey, shiftKey }: KeyboardEvent): 1 | -1 | undefined {
  if (altKey || ctrlKey || metaKey || shiftKey) return undefined;
  if (key === 'ArrowDown') return 1;
  return key === 'ArrowUp' ? -1 : undefined;
}

function follow(event: KeyboardEvent) {
  const list = listInFront;
  const step = stepOf(event);
  if (!list || !step || event.defaultPrevented || document.querySelector(covers)) return;
  if (event.target instanceof Element && event.target.closest(usesArrows)) return;
  const row = neighborOf(rowsIn(list), step);
  event.preventDefault();
  if (!row) return;
  row.click();
  if (list.contains(document.activeElement)) row.focus();
}

export function rememberNeighbor(): () => boolean {
  const rows = listInFront ? rowsIn(listInFront) : [];
  const row = neighborOf(rows, 1) ?? neighborOf(rows, -1);
  return () => {
    if (!row?.isConnected) return false;
    row.click();
    return true;
  };
}

export function useArrowsInList(enabled: boolean, shown: string | undefined) {
  const ref = useRef<TamaguiElement>(null);
  const listens = useIsFocused() && enabled;

  useEffect(() => {
    const list = ref.current;
    if (!listens || !(list instanceof HTMLElement)) return undefined;
    listInFront = list;
    window.addEventListener('keydown', follow);
    return () => {
      window.removeEventListener('keydown', follow);
      if (listInFront === list) listInFront = undefined;
    };
  }, [listens]);

  useEffect(() => {
    if (listens && shown) {
      listInFront?.querySelector('[aria-current=true]')?.scrollIntoView({ block: 'nearest' });
    }
  }, [listens, shown]);

  return { ref };
}
