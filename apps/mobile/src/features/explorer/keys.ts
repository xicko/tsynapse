import type { FolderWish } from './provider';
import type { Spot } from './spot';

export const explorerKeys = {
  jobs: (deviceId: string) => ['explorer', deviceId, 'jobs'] as const,
  places: (deviceId: string) => ['explorer', deviceId, 'places'] as const,
  folder: ({ spot, ...rest }: FolderWish) =>
    ['explorer', spot.deviceId, 'folder', spot.placeId, spot.path, rest] as const,
  entry: ({ deviceId, placeId, path }: Spot) =>
    ['explorer', deviceId, 'entry', placeId, path] as const,
  serverKey: (deviceId: string, placeId: string) =>
    ['explorer', deviceId, 'server-key', placeId] as const,
  address: ({ deviceId, placeId, path }: Spot, hubAddress: string) =>
    ['explorer', deviceId, 'address', placeId, path, hubAddress] as const,
  thumbnail: ({ deviceId, placeId, path }: Spot, changedAt: string | undefined) =>
    ['explorer', deviceId, 'thumbnail', placeId, path, changedAt] as const,
};
