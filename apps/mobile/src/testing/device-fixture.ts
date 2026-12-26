import type { Device, DeviceConfig, NetworkCard } from '@tsynapse/api';

type DeviceOverrides = Partial<Omit<Device, 'config'>> & {
  readonly config?: Partial<DeviceConfig>;
};

export function createDevice({ config, ...overrides }: DeviceOverrides = {}): Device {
  const id = overrides.id ?? 'phone';
  return {
    id,
    name: `${id}.example.test`,
    displayName: id,
    hostname: id,
    os: 'android',
    ownerLogin: 'someone@example.com',
    addresses: ['192.0.2.10', '2001:db8::10'],
    tags: [],
    online: true,
    current: false,
    lastSeenAt: '2026-01-02T03:04:05Z',
    config: { batterySyncEnabled: true, alertsEnabled: true, ...config },
    ...overrides,
  };
}

export const wiredCard: NetworkCard = {
  macAddress: '00:00:5e:00:53:01',
  medium: 'wired',
  source: 'computer',
  lastSeenAt: '2026-01-02T03:04:05Z',
};
