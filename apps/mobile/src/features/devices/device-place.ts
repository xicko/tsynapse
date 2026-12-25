import type { Device, UpdatePlaceInputBody } from '@tsynapse/api';

type Placed = Pick<Device, 'id' | 'displayName' | 'place'>;
type Place = NonNullable<Device['place']>;

export type HomeChoice = NonNullable<UpdatePlaceInputBody['home']>;

export function placeName({ name, isHome }: Pick<Place, 'name' | 'isHome'>): string | undefined {
  if (isHome === undefined) return undefined;
  if (!name) return isHome ? 'Home' : 'Not home';
  return isHome ? `${name} (home)` : name;
}

export function homeChoiceOf({
  isHome,
  homeChosen,
}: Pick<Place, 'isHome' | 'homeChosen'>): HomeChoice {
  if (!homeChosen) return 'automatic';
  return isHome ? 'yes' : 'no';
}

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
