import { createDevice } from '@/testing/device-fixture';

import { orderDevices } from './device-order';

const measuredAt = '2026-01-02T03:04:05Z';
const battery = (level: number) => ({ level, charging: false, measuredAt });

const devices = [
  createDevice({ id: 'old', online: false, lastSeenAt: '2025-01-01T00:00:00Z' }),
  createDevice({ id: 'never', online: false, lastSeenAt: undefined }),
  createDevice({ id: 'full', battery: battery(100) }),
  createDevice({ id: 'recent', online: false, lastSeenAt: '2026-01-01T00:00:00Z' }),
  createDevice({ id: 'zebra' }),
  createDevice({ id: 'empty', online: false, battery: battery(0) }),
  createDevice({ id: 'apple' }),
];

const idsOf = (filter: Parameters<typeof orderDevices>[1]) =>
  orderDevices(devices, filter).map(({ id }) => id);

test('the lowest battery comes first, then the devices seen last', () => {
  expect(idsOf('all')).toEqual(['empty', 'full', 'apple', 'zebra', 'recent', 'old', 'never']);
});

test('a filter keeps the order', () => {
  expect(idsOf('online')).toEqual(['full', 'apple', 'zebra']);
  expect(idsOf('offline')).toEqual(['empty', 'recent', 'old', 'never']);
});

test('the list from the hub is not changed', () => {
  const before = devices.map(({ id }) => id);
  orderDevices(devices, 'all');
  expect(devices.map(({ id }) => id)).toEqual(before);
});
