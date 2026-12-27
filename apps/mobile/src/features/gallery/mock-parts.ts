import type { Device } from '@tsynapse/api';

const begun = Date.now();
const minute = 60_000;

export const mockNow = begun;
export const ago = (minutes: number): string => new Date(begun - minutes * minute).toISOString();

export function deviceWith(displayName: string, os: string, online = true): Device {
  return {
    id: `gallery-${os}`,
    name: 'desk.example.test',
    displayName,
    hostname: displayName,
    os,
    addresses: ['192.0.2.10'],
    tags: [],
    online,
    current: false,
    config: { alertsEnabled: true, batterySyncEnabled: true },
  };
}
