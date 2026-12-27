import {
  activeFilters,
  filterQuery,
  noFilter,
  type NotificationFilter,
} from './notification-filter';
import { quickRanges } from './time-range';

const now = new Date(2026, 2, 10, 14, 30).getTime();
const at = (...time: [day: number, hour?: number, minute?: number, second?: number, ms?: number]) =>
  new Date(2026, 2, ...time).toISOString();

test('sends nothing for a filter that is empty', () => {
  expect(filterQuery({ ...noFilter, search: '   ' })).toEqual({});
});

test('sends every choice under the name that the hub knows', () => {
  const filter: NotificationFilter = {
    search: ' train ',
    platform: 'android',
    deviceIds: ['phone', 'tablet'],
    app: { id: 'com.example.chat', name: 'Example Chat' },
    time: {},
    onlyOpen: true,
  };
  expect(filterQuery(filter)).toEqual({
    search: 'train',
    platform: 'android',
    deviceId: ['phone', 'tablet'],
    appId: 'com.example.chat',
    open: true,
  });
});

test.each([
  [{ from: '2026-03-09T18:00' }, { since: at(9, 18) }],
  [{ until: '2026-03-01' }, { until: at(1, 23, 59, 59, 999) }],
  [
    { from: '2026-03-05', until: '2026-03-07' },
    { since: at(5), until: at(7, 23, 59, 59, 999) },
  ],
  [
    { from: '2026-03-07T10:00', until: '2026-03-07T10:00' },
    { since: at(7, 10), until: at(7, 10, 0, 59, 999) },
  ],
])('the range %j holds the whole of what it names', (time, bounds) => {
  expect(filterQuery({ ...noFilter, time })).toEqual(bounds);
});

test.each([
  [{ from: '2026-03-09T18:00' }, 'Yesterday 18:00 to now'],
  [{ from: '2026-03-10' }, 'Today'],
  [{ from: '2026-03-10', until: '2026-03-10' }, 'Today'],
  [{ from: '2026-03-04' }, '4 Mar to now'],
  [{ from: '2026-03-04', until: '2026-03-10' }, '4 Mar to today'],
  [{ from: '2026-03-09T18:00', until: '2026-03-09T20:15' }, 'Yesterday 18:00 to 20:15'],
  [{ from: '2026-03-09', until: '2026-03-09T20:15' }, 'Yesterday until 20:15'],
  [{ from: '2026-03-09T18:00', until: '2026-03-09' }, 'Yesterday from 18:00'],
  [{ until: '2025-12-01' }, 'Until 1 Dec 2025'],
  [{ until: '2026-03-09T18:00' }, 'Until yesterday 18:00'],
])('the range %j is said in short words', (time, label) => {
  const filter = { ...noFilter, time };
  expect(activeFilters(filter, () => undefined, now)).toEqual([
    { key: 'time', label, without: noFilter },
  ]);
});

test('only yesterday ends, so new messages come into each other shortcut', () => {
  expect(quickRanges(now).map(({ span }) => span)).toEqual([
    { from: '2026-03-10T13:30' },
    { from: '2026-03-10' },
    { from: '2026-03-09', until: '2026-03-09' },
    { from: '2026-03-04' },
  ]);
});

test('names each active filter and removes only that one', () => {
  const filter: NotificationFilter = {
    search: 'rain',
    platform: 'windows',
    deviceIds: ['desk', 'laptop'],
    app: { id: 'com.example.chat', name: 'Example Chat' },
    time: { from: '2026-03-04', until: '2026-03-10' },
    onlyOpen: true,
  };
  const active = activeFilters(filter, (id) => (id === 'desk' ? 'Desk' : undefined), now);
  expect(active.map(({ label }) => label)).toEqual([
    'App: Example Chat',
    'OS: Windows',
    'Device: Desk',
    'Device: laptop',
    '4 Mar to today',
    'Still open',
  ]);
  expect(active[2]?.without).toEqual({ ...filter, deviceIds: ['laptop'] });
  expect(active[4]?.without).toEqual({ ...filter, time: {} });
  expect(active[5]?.without).toEqual({ ...filter, onlyOpen: false });
  expect(activeFilters(noFilter, () => undefined, now)).toEqual([]);
});
