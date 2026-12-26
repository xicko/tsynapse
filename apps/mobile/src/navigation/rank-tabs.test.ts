import { completeOrder, countOpening, moveTab, rankTabs, scoreOf, type TabUse } from './rank-tabs';
import { tabs, type TabName } from './tabs';

const day = 24 * 60 * 60 * 1_000;
const now = Date.UTC(2026, 0, 31);
const usual = tabs.map(({ name }) => name);

function openings(times: Partial<Record<TabName, number>>, at = now): TabUse {
  return Object.entries(times).reduce<TabUse>(
    (use, [name, count]) =>
      Array.from({ length: count }).reduce<TabUse>(
        (before) => countOpening(before, name as TabName, at),
        use,
      ),
    {},
  );
}

test('without any use the pages stay in their usual order', () => {
  expect(rankTabs([], {}, now)).toEqual(usual);
});

test('what is opened most comes first, behind the devices', () => {
  const use = openings({ devices: 1, crons: 30, storage: 12, message: 5 });
  expect(rankTabs(usual, use, now).slice(0, 5)).toEqual([
    'devices',
    'crons',
    'storage',
    'message',
    'notifications',
  ]);
});

test('a small lead and a single look change nothing', () => {
  expect(rankTabs(usual, openings({ notifications: 10, agents: 12 }), now)).toEqual(usual);
  expect(rankTabs(usual, openings({ copied: 1 }), now)).toEqual(usual);
});

test('what was used long ago counts less', () => {
  const use = { ...openings({ crons: 40 }, now - 60 * day), ...openings({ storage: 5 }) };
  expect(scoreOf(use.crons, now)).toBeLessThan(1);
  expect(rankTabs(usual, use, now)[1]).toBe('storage');
});

test('an order from an older app is completed, and the devices go first', () => {
  const order = completeOrder(['message', 'devices', 'message']);
  expect(order.slice(0, 3)).toEqual(['devices', 'message', 'notifications']);
  expect([...order].sort()).toEqual([...usual].sort());
});

test('a page moves by one place and never before the devices', () => {
  expect(moveTab(['devices', 'message', 'storage'], 'storage', -1)).toEqual([
    'devices',
    'storage',
    'message',
  ]);
  const order = ['devices', 'message', 'storage'] as const;
  expect(moveTab(order, 'message', -1)).toEqual(order);
  expect(moveTab(order, 'storage', 1)).toEqual(order);
  expect(moveTab(order, 'devices', 1)).toEqual(order);
});
