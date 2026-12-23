import type { ThemeName } from '@tsynapse/ui';
import { Appearance } from 'react-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

export const themeChoices = ['system', 'light', 'dark'] as const;

export type ThemeChoice = (typeof themeChoices)[number];

type ThemeState = {
  readonly choice: ThemeChoice;
  readonly theme: ThemeName;
  readonly choose: (choice: ThemeChoice) => void;
};

const systemTheme = (): ThemeName => (Appearance.getColorScheme() === 'light' ? 'light' : 'dark');

const themeOf = (choice: ThemeChoice): ThemeName => (choice === 'system' ? systemTheme() : choice);

const savedChoice = (): ThemeChoice =>
  themeChoices.find((choice) => choice === storage.getString(storageKeys.theme)) ?? 'system';

export const useThemeStore = create<ThemeState>((set) => ({
  choice: savedChoice(),
  theme: themeOf(savedChoice()),
  choose: (choice) => {
    storage.set(storageKeys.theme, choice);
    set({ choice, theme: themeOf(choice) });
  },
}));

Appearance.addChangeListener(() =>
  useThemeStore.setState(({ choice }) => ({ theme: themeOf(choice) })),
);
