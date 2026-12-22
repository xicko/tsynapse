import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

type LockState = {
  readonly lockEnabled: boolean;
  readonly unlocked: boolean;
  readonly setLockEnabled: (enabled: boolean) => void;
  readonly unlock: () => void;
};

export const useLockStore = create<LockState>((set) => ({
  lockEnabled: storage.getString(storageKeys.biometricLock) === 'on',
  unlocked: false,
  setLockEnabled: (lockEnabled) => {
    storage.set(storageKeys.biometricLock, lockEnabled ? 'on' : 'off');
    set({ lockEnabled, unlocked: true });
  },
  unlock: () => set({ unlocked: true }),
}));
