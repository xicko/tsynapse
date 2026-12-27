import {
  activeFilters,
  filterQuery,
  noFilter,
  type NotificationFilter,
} from './notification-filter';

const now = new Date(2026, 2, 10, 14, 30).getTime();
const localDay = (day: number) => new Date(2026, 2, day).toISOString();

test('sends nothing for a filter that is empty', () => {
  expect(filterQuery({ ...noFilter, search: '   ' }, now)).toEqual({});
});

test('sends every choice under the name that the hub knows', () => {
  const filter: NotificationFilter = {
    search: ' train ',
    platform: 'android',
    deviceIds: ['phone', 'tablet'],
    app: { id: 'com.example.chat', name: 'Example Chat' },
    period: 'any',
    onlyOpen: true,
  };
  expect(filterQuery(filter, now)).toEqual({
    search: 'train',
    platform: 'android',
    deviceId: ['phone', 'tablet'],
    appId: 'com.example.chat',
    open: true,
  });
});

test.each([
  ['today', { since: localDay(10) }],
  ['yesterday', { since: localDay(9), until: new Date(2026, 2, 9, 23, 59, 59, 999).toISOString() }],
  ['week', { since: localDay(3) }],
] as const)('counts %s in days of this device', (period, bounds) => {
  expect(filterQuery({ ...noFilter, period }, now)).toEqual(bounds);
});

test('own days reach from the first moment of the first one to the last of the last one', () => {
  const period = { first: '2026-03-05', last: '2026-03-07' };
  const filter = { ...noFilter, period };
  expect(filterQuery(filter, now)).toEqual({
    since: localDay(5),
    until: new Date(2026, 2, 7, 23, 59, 59, 999).toISOString(),
  });
  expect(activeFilters(filter, () => undefined)).toEqual([
    { key: 'period', label: 'Thu 5 Mar 2026 – Sat 7 Mar 2026', without: noFilter },
  ]);
});

test('a period keeps the same query during a day and moves with the next one', () => {
  const today = { ...noFilter, period: 'today' } as const;
  expect(filterQuery(today, now + 60_000)).toEqual(filterQuery(today, now));
  expect(filterQuery(today, now + 24 * 60 * 60_000)).toEqual({ since: localDay(11) });
});

test('names each active filter and removes only that one', () => {
  const filter: NotificationFilter = {
    search: 'rain',
    platform: 'windows',
    deviceIds: ['desk', 'laptop'],
    app: { id: 'com.example.chat', name: 'Example Chat' },
    period: 'week',
    onlyOpen: true,
  };
  const active = activeFilters(filter, (id) => (id === 'desk' ? 'Desk' : undefined));
  expect(active.map(({ label }) => label)).toEqual([
    'App: Example Chat',
    'OS: Windows',
    'Device: Desk',
    'Device: laptop',
    'Past 7 days',
    'Still open',
  ]);
  expect(active[2]?.without).toEqual({ ...filter, deviceIds: ['laptop'] });
  expect(active[4]?.without).toEqual({ ...filter, period: 'any' });
  expect(active[5]?.without).toEqual({ ...filter, onlyOpen: false });
  expect(activeFilters(noFilter, () => undefined)).toEqual([]);
});
