import { create } from 'zustand';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { FeedRows } from './feed-rows.web';
import type { MovingRow } from './moving-rows';

const rowHeight = 72;
const usualViewport = 800;
const reportsEvery = 16;

const useCount = create<{ readonly count: number }>(() => ({ count: 0 }));
const scroller = { current: null };
let viewport = usualViewport;

const rowsOf = (count: number): readonly MovingRow<string>[] =>
  Array.from({ length: count }, (_, index) => {
    const row = `note ${count - index}`;
    return { key: row, row };
  });

function Feed() {
  const count = useCount((state) => state.count);
  return (
    <FeedRows
      list={scroller}
      rows={rowsOf(count)}
      renderRow={({ row }) => <p>{row}</p>}
      headings={[]}
      upwards
      gap={0}
      column={undefined}
      empty={<p />}
      footer={<p />}
      followScroll={() => undefined}
      onEndReached={undefined}
      refreshing={false}
      refresh={() => undefined}
    />
  );
}

const list = () => document.querySelector<HTMLElement>('[data-testid=feed-list]') ?? document.body;
const contentHeight = () => useCount.getState().count * rowHeight;
const end = () => contentHeight() - viewport;

const scrollTo = (offset: number) =>
  doing(() => {
    jest.setSystemTime(Date.now() + reportsEvery);
    list().scrollTop = offset;
    list().dispatchEvent(new Event('scroll'));
  });

const arrive = () => doing(() => useCount.setState(({ count }) => ({ count: count + 1 })));

let remove = () => Promise.resolve();

beforeEach(async () => {
  viewport = usualViewport;
  useCount.setState({ count: 0 });
  remove = await drawInBrowser(<Feed />, 1_000, usualViewport);
  Object.defineProperties(HTMLElement.prototype, {
    offsetHeight: {
      configurable: true,
      get(this: HTMLElement) {
        if (this.dataset['testid'] === 'feed-list') return viewport;
        return this.dataset['index'] === undefined ? 0 : rowHeight;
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
  await doing(() => useCount.setState({ count: 200 }));
  await scrollTo(end());
});

afterEach(() => remove());

test('stays at the newest note while something above or below takes room', async () => {
  const before = end();
  viewport -= 30;
  await scrollTo(before);
  await arrive();
  expect(list().scrollTop).toBeGreaterThanOrEqual(end());
});

test('stays at the newest note when a line above takes room and the list moves with it', async () => {
  const before = end();
  viewport -= 80;
  await scrollTo(before - 56);
  await arrive();
  expect(list().scrollTop).toBeGreaterThanOrEqual(end());
});

test('leaves the place alone after the reader moved up', async () => {
  await scrollTo(end() - 300);
  await arrive();
  expect(list().scrollTop).toBeLessThan(end() - 200);
});

test('follows again after the reader came back to the newest note', async () => {
  await scrollTo(end() - 300);
  await scrollTo(end());
  await arrive();
  expect(list().scrollTop).toBeGreaterThanOrEqual(end());
});
