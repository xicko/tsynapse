import { endMark, rowMark } from '@/virtual-list/marks';

const key = 'scroll-places';
const patience = 15_000;
const exact = 1;
const pause = 50;
const stillLooks = 10;
const atEnd = 40;
const ownMoves = ['wheel', 'pointerdown', 'keydown'] as const;

type Box = { readonly left: number; readonly width: number; readonly nth: number };
type Row = { readonly name: string; readonly offset: number };
type Place = { readonly box: Box; readonly top: number; readonly row?: Row };
type Kept = { readonly address: string; readonly places: readonly Place[] };
type Scroller = { readonly element: HTMLElement; readonly box: Box };

const address = () => window.location.pathname + window.location.search;
const topOf = (element: Element) => element.getBoundingClientRect().top;

function scrollers(): readonly Scroller[] {
  const seen = new Map<string, number>();
  return Array.from(document.querySelectorAll<HTMLElement>('div')).flatMap((element) => {
    if (element.clientHeight === 0) return [];
    if (!['auto', 'scroll'].includes(getComputedStyle(element).overflowY)) return [];
    const { left, width } = element.getBoundingClientRect();
    const nth = seen.get(`${left} ${width}`) ?? 0;
    seen.set(`${left} ${width}`, nth + 1);
    return [{ element, box: { left, width, nth } }];
  });
}

const opensAtEnd = (list: HTMLElement) => list.querySelector(`[${endMark}]`) !== null;

const rowsIn = (list: HTMLElement) =>
  Array.from(list.querySelectorAll<HTMLElement>(`[${rowMark}]`));

function firstRow(list: HTMLElement): Row | undefined {
  const top = topOf(list);
  const row = rowsIn(list).find((one) => one.getBoundingClientRect().bottom > top);
  const name = row?.getAttribute(rowMark);
  return row && name ? { name, offset: topOf(row) - top } : undefined;
}

export function keepScrollPlaces(): void {
  const places = scrollers().flatMap(({ element, box }): Place[] => {
    const { scrollTop: top, scrollHeight, clientHeight } = element;
    const isAtEnd = scrollHeight - clientHeight - top <= atEnd;
    if (opensAtEnd(element) ? isAtEnd : top === 0) return [];
    const row = firstRow(element);
    return [{ box, top, ...(row && { row }) }];
  });
  const kept: Kept = { address: address(), places };
  window.sessionStorage.setItem(key, JSON.stringify(kept));
}

function takeKept(): Kept | undefined {
  const text = window.sessionStorage.getItem(key);
  window.sessionStorage.removeItem(key);
  return text ? (JSON.parse(text) as Kept) : undefined;
}

function moveBy(list: HTMLElement, distance: number): boolean {
  if (Math.abs(distance) <= exact) return true;
  list.scrollTop += distance;
  return false;
}

function put(list: HTMLElement, { top, row }: Place): boolean {
  if (!row) return moveBy(list, top - list.scrollTop);
  const rows = rowsIn(list);
  const wanted = rows.find((one) => one.getAttribute(rowMark) === row.name);
  if (wanted) return moveBy(list, topOf(wanted) - topOf(list) - row.offset);
  if (rows.length > 0) list.scrollTop += opensAtEnd(list) ? -list.clientHeight : list.clientHeight;
  return false;
}

function sameBox(one: Box, other: Box): boolean {
  return one.left === other.left && one.width === other.width && one.nth === other.nth;
}

export function bringScrollPlacesBack(): () => void {
  const kept = takeKept();
  if (!kept || kept.address !== address() || kept.places.length === 0) return () => undefined;
  const until = performance.now() + patience;
  let still = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const stop = () => {
    clearTimeout(timer);
    for (const move of ownMoves) window.removeEventListener(move, stop, true);
  };

  const look = () => {
    const shown = scrollers();
    const isLate = performance.now() > until;
    const settled = kept.places.map((place) => {
      const list = shown.find(({ box }) => sameBox(box, place.box))?.element;
      if (!list) return false;
      const isThere = put(list, place);
      if (isLate && !isThere) list.scrollTop = place.top;
      return isThere;
    });
    still = settled.every(Boolean) ? still + 1 : 0;
    if (still >= stillLooks || isLate || kept.address !== address()) stop();
    else timer = setTimeout(look, pause);
  };

  for (const move of ownMoves) window.addEventListener(move, stop, true);
  timer = setTimeout(look, pause);
  return stop;
}
