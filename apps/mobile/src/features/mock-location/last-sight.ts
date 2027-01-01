import { storage, storageKeys } from '@/storage/storage';

import type { MapSight } from './map/map-types';

const wholeWorld: MapSight = { center: { latitude: 25, longitude: 15 }, zoom: 1 };

const isSight = (value: unknown): value is MapSight =>
  typeof value === 'object' && value !== null && 'center' in value && 'zoom' in value;

export function lastSight(): MapSight {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.mapSight) ?? 'null');
    return isSight(saved) ? saved : wholeWorld;
  } catch {
    return wholeWorld;
  }
}

export const keepSight = (sight: MapSight): void =>
  storage.set(storageKeys.mapSight, JSON.stringify(sight));
