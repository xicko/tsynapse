import {
  DirectionProvider,
  headerFontFamily,
  tamaguiConfig,
  type ThemeColors,
  type ThemeName,
} from '@tsynapse/ui';
import { DarkTheme, DefaultTheme, ThemeProvider } from 'expo-router/react-navigation';
import { NavigationBar } from 'expo-navigation-bar';
import { StatusBar } from 'expo-status-bar';
import * as SystemUI from 'expo-system-ui';
import { useEffect, type ReactNode } from 'react';
import { I18nManager } from 'react-native';
import { TamaguiProvider } from 'tamagui';

import { useThemeStore } from './theme-store';
import { tintSystemParts } from './tint-system-parts';
import { useThemeColors } from './use-theme-colors';

function navigationTheme(theme: ThemeName, colors: ThemeColors) {
  const base = theme === 'dark' ? DarkTheme : DefaultTheme;
  const { background, color, borderColor, accentText } = colors;
  return {
    ...base,
    colors: {
      ...base.colors,
      background: background,
      card: background,
      text: color,
      border: borderColor,
      primary: accentText,
    },
  };
}

export const headerOptions = {
  headerTitleStyle: { fontFamily: headerFontFamily },
  headerTitleAllowFontScaling: false,
  headerTitleAlign: 'center',
  headerShadowVisible: false,
} as const;

export const lettersInHeader = { maxFontSizeMultiplier: 1.4 } as const;

export function AppTheme({ children }: { readonly children: ReactNode }) {
  const theme = useThemeStore((state) => state.theme);
  const navigation = navigationTheme(theme, useThemeColors());
  const { background } = navigation.colors;
  const marks = theme === 'dark' ? 'light' : 'dark';

  useEffect(() => {
    void SystemUI.setBackgroundColorAsync(background);
  }, [background]);

  useEffect(() => tintSystemParts(theme), [theme]);

  return (
    <TamaguiProvider config={tamaguiConfig} defaultTheme={theme}>
      <ThemeProvider value={navigation}>
        <StatusBar style={marks} />
        <NavigationBar style={marks} />
        <DirectionProvider dir={I18nManager.isRTL ? 'rtl' : 'ltr'}>{children}</DirectionProvider>
      </ThemeProvider>
    </TamaguiProvider>
  );
}
