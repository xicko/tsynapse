import { create } from 'zustand';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { rowMark } from './marks';
import { VirtualList } from './virtual-list.web';

const viewport = 800;
const rowHeight = 50;
const shortHeight = 20;
const headerHeight = 92;
const mostMounted = (viewport + 2 * 1_500) / rowHeight + 2;

type Row = { readonly id: number; readonly isDay?: boolean };
type Shown = {
  readonly rows: readonly Row[];
  readonly opensAt: 'start' | 'end';
  readonly keeps?: 'start' | 'end' | undefined;
  readonly hasHeader?: boolean;
};

const useShown = create<Shown>(() => ({ rows: [], opensAt: 'start' }));
const nearLastRow = jest.fn();
const place = { current: null };

const rowsFrom = (first: number, count: number): readonly Row[] =>
  Array.from({ length: count }, (_, index) => ({ id: first + index }));
const keyOf = ({ id }: Row) => id.toString();
const renderRow = ({ id }: Row) => <p>{id}</p>;

function Rows() {
  const { rows, opensAt, keeps, hasHeader } = useShown();
  if (rows.length === 0) return null;
  return (
    <VirtualList
      ref={place}
      testID="rows"
      rows={rows}
      keyOf={keyOf}
      renderRow={renderRow}
      usualHeight={rowHeight}
      opensAt={opensAt}
      {...(keeps ? { keeps } : {})}
      {...(hasHeader ? { header: <header /> } : {})}
      headings={rows.flatMap(({ isDay }, index) => (isDay ? [index] : []))}
      onNearLastRow={nearLastRow}
    />
  );
}

const mounted = () => [...document.querySelectorAll<HTMLElement>('[data-index]')];
const marginOf = ({ style }: HTMLElement) => parseFloat(style.marginTop);
const idOf = ({ textContent }: HTMLElement) => Number(textContent);
const heightOf = (row: HTMLElement) => (idOf(row) < 0 ? shortHeight : rowHeight);
const aboveRows = () => (useShown.getState().hasHeader ? headerHeight : 0);
const list = () => document.querySelector<HTMLElement>('[data-testid=rows]') ?? document.body;

function contentHeight(): number {
  const rows = mounted();
  const below = parseFloat(rows[0]?.parentElement?.style.paddingBottom ?? '0');
  return rows.reduce((height, row) => height + marginOf(row) + heightOf(row), aboveRows() + below);
}

function topOf(id: number): number | undefined {
  let top = aboveRows() - list().scrollTop;
  for (const row of mounted()) {
    top += marginOf(row);
    if (idOf(row) === id) return top;
    top += heightOf(row);
  }
  return undefined;
}

async function scrollTo(offset: number) {
  await doing(() => {
    list().scrollTop = offset;
    list().dispatchEvent(new Event('scroll'));
  });
}

const show = (shown: Partial<Shown>) => doing(() => useShown.setState(shown));

let remove = () => Promise.resolve();

beforeEach(async () => {
  nearLastRow.mockClear();
  useShown.setState({ rows: [], opensAt: 'start', keeps: undefined, hasHeader: false });
  remove = await drawInBrowser(<Rows />, 1_000, viewport);
  Object.defineProperties(HTMLElement.prototype, {
    offsetHeight: {
      configurable: true,
      get(this: HTMLElement) {
        if (this.firstElementChild?.tagName === 'HEADER') return headerHeight;
        return this.dataset['index'] === undefined ? 0 : heightOf(this);
      },
    },
    scrollHeight: { configurable: true, get: contentHeight },
    getBoundingClientRect: {
      configurable: true,
      value(this: HTMLElement) {
        return new DOMRect(0, 0, 0, this.offsetHeight);
      },
    },
  });
});

afterEach(() => remove());

test('mounts only what is near while thousands of rows are read', async () => {
  let most = 0;
  const observer = new MutationObserver(() => {
    most = Math.max(most, mounted().length);
  });
  observer.observe(document.body, { childList: true, subtree: true });
  await show({ rows: rowsFrom(0, 4_000) });
  const seen = new Set(mounted().map(idOf));
  for (let offset = 0; offset <= 4_000 * rowHeight; offset += 3_000) {
    await scrollTo(offset);
    for (const row of mounted()) seen.add(idOf(row));
  }
  observer.disconnect();
  expect(seen.size).toBe(4_000);
  expect(most).toBeGreaterThan(viewport / rowHeight);
  expect(most).toBeLessThanOrEqual(mostMounted);
  expect(contentHeight()).toBe(4_000 * rowHeight);
});

test('keeps what is read in its place when earlier rows come', async () => {
  await show({ rows: rowsFrom(1_000, 200), opensAt: 'end' });
  await scrollTo(400);
  const before = topOf(1_010);
  await show({ rows: rowsFrom(800, 400) });
  expect(before).toBe(100);
  expect(topOf(1_010)).toBe(before);
});

test('keeps what is read in its place when shorter rows come where the header was', async () => {
  await show({ rows: rowsFrom(0, 200), opensAt: 'end', hasHeader: true });
  await scrollTo(80);
  const before = topOf(0);
  await show({ rows: rowsFrom(-100, 300) });
  expect(before).toBe(12);
  expect(topOf(0)).toBe(before);
});

test('opens at the start and still keeps the place when it is told to', async () => {
  await show({ rows: rowsFrom(1_000, 200), opensAt: 'start', keeps: 'end' });
  expect(topOf(1_000)).toBe(0);
  await show({ rows: rowsFrom(800, 400) });
  expect(topOf(1_000)).toBe(0);
});

test('leaves new rows at the start in sight when it opens there', async () => {
  await show({ rows: rowsFrom(1_000, 200) });
  await show({ rows: rowsFrom(999, 201) });
  expect(topOf(999)).toBe(0);
});

test('keeps the heading of what is seen mounted', async () => {
  const rows = rowsFrom(0, 1_000).map((row) => ({ ...row, isDay: row.id === 10 }));
  await show({ rows });
  await scrollTo(600 * rowHeight);
  const [heading, next] = mounted();
  expect(heading && idOf(heading)).toBe(10);
  expect(heading?.style.position).toBe('sticky');
  expect(next && idOf(next)).toBe(570);
  expect(next?.style.position).toBe('');
  expect(heading?.hasAttribute(rowMark)).toBe(false);
  expect(next?.getAttribute(rowMark)).toBe('570');
  expect(topOf(600)).toBe(0);
});

test('tells once for each length that the last row is near', async () => {
  await show({ rows: rowsFrom(0, 200) });
  expect(nearLastRow).not.toHaveBeenCalled();
  await scrollTo(200 * rowHeight - viewport);
  await scrollTo(200 * rowHeight - viewport - 100);
  expect(nearLastRow).toHaveBeenCalledTimes(1);
  await show({ rows: rowsFrom(0, 210) });
  expect(nearLastRow).toHaveBeenCalledTimes(2);
  await show({ rows: rowsFrom(0, 400) });
  expect(nearLastRow).toHaveBeenCalledTimes(2);
});

test('looks for the far end at the top when it opens at the end', async () => {
  await show({ rows: rowsFrom(0, 200), opensAt: 'end' });
  await scrollTo(200 * rowHeight - viewport);
  expect(nearLastRow).not.toHaveBeenCalled();
  await scrollTo(1_000);
  expect(nearLastRow).toHaveBeenCalledTimes(1);
});
