import '@/desktop/older-webkit';

import { ToastHost } from '@tsynapse/ui';
import { Stack } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { useEffect } from 'react';
import { KeyboardProvider } from 'react-native-keyboard-controller';

import { DesktopLink } from '@/desktop/desktop-link';
import { AppTheme } from '@/theme/app-theme';
import { useAppFonts } from '@/theme/use-app-fonts';

void SplashScreen.preventAutoHideAsync();

export default function RootLayout() {
  const fontsReady = useAppFonts();

  useEffect(() => {
    if (fontsReady) void SplashScreen.hideAsync();
  }, [fontsReady]);

  if (!fontsReady) return null;
  return (
    <AppTheme>
      <KeyboardProvider>
        <Stack screenOptions={{ headerShown: false, animation: 'fade' }} />
        <DesktopLink />
        <ToastHost />
      </KeyboardProvider>
    </AppTheme>
  );
}
