import { endMark, rowMark } from '@/virtual-list/marks';

import { bringScrollPlacesBack, keepScrollPlaces } from './scroll-places';

const viewport = 500;
const rowHeight = 100;

type Wanted = { readonly rows: readonly string[]; readonly opensAtEnd?: boolean };
type List = Wanted & { readonly element: HTMLElement; readonly grow: (next: Wanted) => void };

function box(top: number, height: number): DOMRect {
  return { top, height, bottom: top + height, left: 80, width: 400 } as DOMRect;
}

function drawList(first: Wanted, height = viewport): List {
  const element = document.createElement('div');
  element.style.overflowY = 'auto';
  document.body.append(element);
  let shown = first;
  let scrolled = 0;
  const most = () => Math.max(0, shown.rows.length * rowHeight - height);
  const draw = () => {
    const from = Math.max(0, Math.floor(scrolled / rowHeight) - 1);
    const near = shown.rows.slice(from, from + height / rowHeight + 3);
    const inside = document.createElement('section');
    if (shown.opensAtEnd) inside.setAttribute(endMark, '');
    near.forEach((name, place) => {
      const row = document.createElement('p');
      row.setAttribute(rowMark, name);
      row.getBoundingClientRect = () => box((from + place) * rowHeight - scrolled, rowHeight);
      inside.append(row);
    });
    element.replaceChildren(inside);
  };
  Object.defineProperties(element, {
    clientHeight: { get: () => height },
    scrollHeight: { get: () => Math.max(height, shown.rows.length * rowHeight) },
    scrollTop: {
      get: () => scrolled,
      set: (wanted: number) => {
        scrolled = Math.min(most(), Math.max(0, wanted));
        draw();
      },
    },
  });
  element.getBoundingClientRect = () => box(0, height);
  const grow = (next: Wanted) => {
    shown = next;
    draw();
  };
  draw();
  return { ...first, element, grow };
}

const names = (from: number, to: number) =>
  Array.from({ length: to - from }, (_, index) => `row ${from + index}`);

const loadedAgain = () => document.body.replaceChildren();

beforeEach(() => {
  jest.useFakeTimers();
  loadedAgain();
  window.sessionStorage.clear();
  window.history.replaceState(null, '', '/agents');
});

afterEach(() => jest.useRealTimers());

test('the row that was read is back at its height, also below newer rows', () => {
  drawList({ rows: names(0, 60) }).element.scrollTop = 3_030;
  keepScrollPlaces();
  loadedAgain();
  const { element, grow } = drawList({ rows: [] });
  bringScrollPlacesBack();
  jest.advanceTimersByTime(1_000);
  grow({ rows: ['new', ...names(0, 20)] });
  jest.advanceTimersByTime(1_000);
  grow({ rows: ['new', ...names(0, 60)] });
  jest.advanceTimersByTime(3_000);
  expect(element.scrollTop).toBe(3_130);
});

test('a conversation comes back where it was read, and stays at its end otherwise', () => {
  const conversation = { rows: names(0, 40), opensAtEnd: true };
  drawList(conversation).element.scrollTop = 1_250;
  keepScrollPlaces();
  loadedAgain();
  const read = drawList({ rows: [...names(0, 40), 'an answer'], opensAtEnd: true }).element;
  read.scrollTop = 9_999;
  bringScrollPlacesBack();
  jest.advanceTimersByTime(3_000);
  expect(read.scrollTop).toBe(1_250);

  read.scrollTop = 9_999;
  keepScrollPlaces();
  loadedAgain();
  const { element } = drawList({ rows: names(0, 45), opensAtEnd: true });
  element.scrollTop = 9_999;
  bringScrollPlacesBack();
  jest.advanceTimersByTime(3_000);
  expect(element.scrollTop).toBe(4_000);
});

test('whoever scrolls meanwhile keeps the place', () => {
  drawList({ rows: names(0, 60) }).element.scrollTop = 3_000;
  keepScrollPlaces();
  loadedAgain();
  const { element, grow } = drawList({ rows: [] });
  bringScrollPlacesBack();
  jest.advanceTimersByTime(500);
  window.dispatchEvent(new Event('wheel'));
  grow({ rows: names(0, 60) });
  jest.advanceTimersByTime(3_000);
  expect(element.scrollTop).toBe(0);
});

test('a place counts once and only for its own page', () => {
  drawList({ rows: names(0, 60) }).element.scrollTop = 3_000;
  keepScrollPlaces();
  loadedAgain();
  const { element } = drawList({ rows: names(0, 60) });
  window.history.replaceState(null, '', '/devices');
  bringScrollPlacesBack();
  jest.advanceTimersByTime(3_000);
  window.history.replaceState(null, '', '/agents');
  bringScrollPlacesBack();
  jest.advanceTimersByTime(3_000);
  expect(element.scrollTop).toBe(0);
});

test('a row that is gone leaves about the same height', () => {
  drawList({ rows: names(0, 60) }).element.scrollTop = 3_000;
  keepScrollPlaces();
  loadedAgain();
  const { element } = drawList({ rows: [...names(0, 30), ...names(31, 60)] });
  bringScrollPlacesBack();
  jest.advanceTimersByTime(20_000);
  expect(element.scrollTop).toBe(3_000);
});
