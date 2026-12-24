import type { Device } from '@tsynapse/api';

type Placed = Pick<Device, 'id' | 'displayName' | 'place'>;

export function besideOf(device: Placed, devices: readonly Placed[]): readonly string[] {
  const { id, place } = device;
  if (!place) return [];
  return devices
    .filter((other) => other.id !== id && other.place?.id === place.id)
    .map(({ displayName }) => displayName);
}

export function wayTo({ connection }: Pick<Device, 'connection'>): string | undefined {
  if (!connection) return undefined;
  const { way, relay } = connection;
  switch (way) {
    case 'direct':
      return 'Direct';
    case 'relay':
      return relay ? `Through the relay ${relay}` : 'Through a relay';
    case 'peer-relay':
      return 'Through another of your devices';
    case 'idle':
      return relay ? `Idle, nearest relay ${relay}` : 'Idle';
  }
}
