import type { MockLocation } from '@tsynapse/api';

export const aLocation: MockLocation = {
  deviceId: 'phone',
  revision: 1,
  phoneRevision: 1,
  state: 'running',
  points: [
    { latitude: 52.5163, longitude: 13.3777 },
    { latitude: 52.5074, longitude: 13.3326 },
  ],
  metersPerSecond: 5,
  repeat: 'loop',
  isPaused: false,
  travelled: 0,
  now: '2026-01-01T12:00:00Z',
  since: '2026-01-01T12:00:00Z',
  endsAt: '2026-01-01T13:00:00Z',
  mayLastUntil: '2026-01-01T13:00:00Z',
};
