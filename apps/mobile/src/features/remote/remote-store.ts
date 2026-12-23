import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

type RemoteState = {
  readonly deviceId: string | null;
  readonly selectDevice: (deviceId: string) => void;
};

export const useRemoteStore = create<RemoteState>((set) => ({
  deviceId: storage.getString(storageKeys.remoteDevice) ?? null,
  selectDevice: (deviceId) => {
    storage.set(storageKeys.remoteDevice, deviceId);
    set({ deviceId });
  },
}));
