import { createDevice } from '@/testing/device-fixture';

import { deviceGroups } from './device-groups';

const battery = { level: 0, charging: false, measuredAt: '2026-01-02T03:04:05Z' };

const devices = [
  createDevice({ id: 'never', online: false, lastSeenAt: undefined }),
  createDevice({ id: 'old', online: false, lastSeenAt: '2025-01-01T00:00:00Z', battery }),
  createDevice({ id: 'zebra' }),
  createDevice({ id: 'recent', online: false, lastSeenAt: '2026-01-01T00:00:00Z' }),
  createDevice({ id: 'apple' }),
  createDevice({ id: 'mine', current: true }),
];

test('this device leads, what is on keeps its place, and what is off is ordered by when it left', () => {
  const groups = deviceGroups(devices).map(({ label, items }) => [
    label,
    items.map(({ id }) => id).join(' '),
  ]);
  expect(groups).toEqual([
    ['This device', 'mine'],
    ['Online', 'apple zebra'],
    ['Offline', 'recent old never'],
  ]);
});
