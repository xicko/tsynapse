import { DirectionProvider, headerFontFamily, tamaguiConfig, type ThemeName } from '@tsynapse/ui';
import { DarkTheme, DefaultTheme, ThemeProvider } from 'expo-router/react-navigation';
import { StatusBar } from 'expo-status-bar';
import * as SystemUI from 'expo-system-ui';
import { useEffect, type ReactNode } from 'react';
import { I18nManager } from 'react-native';
import { TamaguiProvider } from 'tamagui';

import { useThemeStore } from './theme-store';
import { tintSystemParts } from './tint-system-parts';

function navigationTheme(theme: ThemeName) {
  const base = theme === 'dark' ? DarkTheme : DefaultTheme;
  const { background, color, borderColor, accentText } = tamaguiConfig.themes[theme];
  return {
    ...base,
    colors: {
      ...base.colors,
      background: background.val,
      card: background.val,
      text: color.val,
      border: borderColor.val,
      primary: accentText.val,
    },
  };
}

export const headerOptions = {
  headerTitleStyle: { fontFamily: headerFontFamily },
  headerTitleAlign: 'center',
  headerShadowVisible: false,
} as const;

export function AppTheme({ children }: { readonly children: ReactNode }) {
  const theme = useThemeStore((state) => state.theme);
  const navigation = navigationTheme(theme);
  const { background } = navigation.colors;

  useEffect(() => {
    void SystemUI.setBackgroundColorAsync(background);
  }, [background]);

  useEffect(() => tintSystemParts(theme), [theme]);

  return (
    <TamaguiProvider config={tamaguiConfig} defaultTheme={theme}>
      <ThemeProvider value={navigation}>
        <StatusBar style={theme === 'dark' ? 'light' : 'dark'} />
        <DirectionProvider dir={I18nManager.isRTL ? 'rtl' : 'ltr'}>{children}</DirectionProvider>
      </ThemeProvider>
    </TamaguiProvider>
  );
}
