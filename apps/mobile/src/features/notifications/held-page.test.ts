import type { Notification } from '@tsynapse/api';

import { joinHeld } from './held-page';

const shown = (id: string, title = id): Notification => ({
  id,
  title,
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  postedAt: '2026-01-02T03:04:05Z',
});
const held = { items: [shown('2'), shown('1')], nextCursor: 'after 1', known: 'a' };

test('an answer without an order is the whole page', () => {
  const page = { items: [shown('3')], known: 'b' };
  expect(joinHeld(page, held)).toEqual(page);
});

test('what the answer leaves out stays as it was', () => {
  const [second] = held.items;
  const page = joinHeld(
    {
      items: [shown('3'), shown('1', 'changed')],
      order: ['3', '2', '1'],
      nextCursor: 'after 1',
      known: 'b',
    },
    held,
  );
  expect(page).toEqual({
    items: [shown('3'), second, shown('1', 'changed')],
    nextCursor: 'after 1',
    known: 'b',
  });
  expect(page?.items[1]).toBe(second);
});

test('what is not in the order is gone', () => {
  expect(joinHeld({ items: [], order: ['2'], known: 'b' }, held)?.items).toEqual([shown('2')]);
});

test('an order that names something unknown gives no page', () => {
  expect(joinHeld({ items: [], order: ['4', '2'], known: 'b' }, held)).toBeUndefined();
});
