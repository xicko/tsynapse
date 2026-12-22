import type { ThemeName } from '@tsynapse/ui';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

type ThemeState = {
  readonly theme: ThemeName;
  readonly toggleTheme: () => void;
};

export const useThemeStore = create<ThemeState>((set, get) => ({
  theme: storage.getString(storageKeys.theme) === 'light' ? 'light' : 'dark',
  toggleTheme: () => {
    const theme = get().theme === 'light' ? 'dark' : 'light';
    storage.set(storageKeys.theme, theme);
    set({ theme });
  },
}));
