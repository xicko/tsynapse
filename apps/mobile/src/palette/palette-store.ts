import { Platform } from 'react-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

export const hasPalette = Platform.OS === 'web';

const mostRecent = 5;

type PaletteState = {
  readonly open: boolean;
  readonly recent: readonly string[];
  readonly show: () => void;
  readonly hide: () => void;
  readonly remember: (entryId: string) => void;
};

function savedRecent(): readonly string[] {
  return (storage.getString(storageKeys.recentEntries) ?? '').split('\n').filter(Boolean);
}

export const usePaletteStore = create<PaletteState>((set, get) => ({
  open: false,
  recent: savedRecent(),
  show: () => set({ open: true }),
  hide: () => set({ open: false }),
  remember: (entryId) => {
    const others = get().recent.filter((id) => id !== entryId);
    const recent = [entryId, ...others].slice(0, mostRecent);
    storage.set(storageKeys.recentEntries, recent.join('\n'));
    set({ recent });
  },
}));
