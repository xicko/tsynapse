import { storage, storageKeys } from '@/storage/storage';

const keyOf = (deviceId: string) => `${storageKeys.lastCamera}/${deviceId}`;

export const lastCamera = (deviceId: string): string | undefined =>
  storage.getString(keyOf(deviceId));

export const keepCamera = (deviceId: string, cameraId: string): void =>
  storage.set(keyOf(deviceId), cameraId);
