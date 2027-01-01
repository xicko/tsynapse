import type { EveryAnswer } from './answer-types.ts';
import { at, now } from './basics.ts';

export const mockLocationAnswers = {
  '/devices/{deviceId}/mock-location': {
    deviceId: 'phone',
    revision: 3,
    state: 'running',
    points: [
      { latitude: 52.5163, longitude: 13.3777 },
      { latitude: 52.5145, longitude: 13.3501 },
      { latitude: 52.5074, longitude: 13.3326 },
    ],
    metersPerSecond: 5,
    repeat: 'back-and-forth',
    isPaused: false,
    travelled: 420,
    since: at(-2),
    endsAt: at(43),
    mayLastUntil: at(43),
    startedBy: { kind: 'device', name: 'laptop' },
    now,
    phoneRevision: 3,
  },
  '/mock-locations': {
    items: [
      {
        deviceId: 'phone',
        state: 'running',
        isPaused: false,
        endsAt: at(43),
        startedBy: { kind: 'device', name: 'laptop' },
        isConfirmed: true,
        mayLastUntil: at(43),
      },
    ],
  },
  '/map/places': {
    items: [
      { name: 'Brandenburger Tor, Pariser Platz, Berlin', latitude: 52.5163, longitude: 13.3777 },
    ],
    credit: [{ text: '© OpenStreetMap', url: 'https://www.openstreetmap.org/copyright' }],
  },
} satisfies Partial<EveryAnswer>;
