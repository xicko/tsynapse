import { t } from '@lingui/core/macro';
import { showColor, usualColor, type ColorName, type ThemeName } from '@tsynapse/ui';
import { Appearance } from 'react-native';
import { tsynapseNative } from 'tsynapse-native';
import { create } from 'zustand';

import { whenChangedElsewhere } from '@/storage/other-windows';
import { storage, storageKeys } from '@/storage/storage';

import { fadeOver } from './fade-over';

export const themeChoices = ['system', 'light', 'dark'] as const;

export const colorChoices = [
  { value: 'indigo', label: t`Indigo` },
  { value: 'blue', label: t`Blue` },
  { value: 'teal', label: t`Teal` },
  { value: 'green', label: t`Green` },
  { value: 'orange', label: t`Orange` },
  { value: 'pink', label: t`Pink` },
  { value: 'violet', label: t`Violet` },
  { value: 'graphite', label: t`Graphite` },
] as const satisfies readonly { readonly value: ColorName; readonly label: string }[];

export type ThemeChoice = (typeof themeChoices)[number];

type ThemeState = {
  readonly choice: ThemeChoice;
  readonly theme: ThemeName;
  readonly color: ColorName;
  readonly choose: (choice: ThemeChoice) => void;
  readonly chooseColor: (color: ColorName) => void;
};

const systemTheme = (): ThemeName => (Appearance.getColorScheme() === 'light' ? 'light' : 'dark');

const themeOf = (choice: ThemeChoice): ThemeName => (choice === 'system' ? systemTheme() : choice);

const savedChoice = (): ThemeChoice =>
  themeChoices.find((choice) => choice === storage.getString(storageKeys.theme)) ?? 'system';

const savedColor = (): ColorName =>
  colorChoices.find(({ value }) => value === storage.getString(storageKeys.color))?.value ??
  usualColor;

function wear(color: ColorName) {
  showColor(color);
  tsynapseNative.look?.setColor(color);
}

export const useThemeStore = create<ThemeState>((set, get) => ({
  choice: savedChoice(),
  theme: themeOf(savedChoice()),
  color: savedColor(),
  choose: (choice) => {
    storage.set(storageKeys.theme, choice);
    set({ choice, theme: themeOf(choice) });
  },
  chooseColor: (color) => {
    if (color === get().color) return;
    storage.set(storageKeys.color, color);
    changeColor(color);
  },
}));

function changeColor(color: ColorName) {
  fadeOver(() => {
    wear(color);
    useThemeStore.setState({ color });
  });
}

if (useThemeStore.getState().color !== usualColor) wear(useThemeStore.getState().color);

Appearance.addChangeListener(() =>
  useThemeStore.setState(({ choice }) => ({ theme: themeOf(choice) })),
);

whenChangedElsewhere((key) => {
  if (key === storageKeys.color) changeColor(savedColor());
  if (key !== storageKeys.theme) return;
  const choice = savedChoice();
  useThemeStore.setState({ choice, theme: themeOf(choice) });
});
