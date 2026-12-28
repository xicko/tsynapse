import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

type OneKeyState = {
  readonly isOn: boolean;
  readonly setOn: (isOn: boolean) => void;
};

export const useOneKeyStore = create<OneKeyState>((set) => ({
  isOn: storage.getBoolean(storageKeys.shortcutsWithOneKey) ?? true,
  setOn: (isOn) => {
    storage.set(storageKeys.shortcutsWithOneKey, isOn);
    set({ isOn });
  },
}));
