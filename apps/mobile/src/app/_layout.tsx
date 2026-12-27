import '@/desktop/older-webkit';

import { HintHost, MenuHost, RestsWhen, ScrollbarHost } from '@tsynapse/ui';
import { ToastsAboveSheets } from '@tsynapse/ui/sheets';
import { Stack } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { useEffect } from 'react';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { KeyboardProvider } from 'react-native-keyboard-controller';
import { useReducedMotion } from 'react-native-reanimated';

import { DesktopLink } from '@/desktop/desktop-link';
import { LeastHeight } from '@/navigation/least-height';
import { AppTheme } from '@/theme/app-theme';
import { useBatterySaver } from '@/theme/battery-saver';
import { useAppFonts } from '@/theme/use-app-fonts';

void SplashScreen.preventAutoHideAsync();

export default function RootLayout() {
  const fontsReady = useAppFonts();
  const isCalm = useReducedMotion();
  const savesBattery = useBatterySaver();

  useEffect(() => {
    if (fontsReady) void SplashScreen.hideAsync();
  }, [fontsReady]);

  if (!fontsReady) return null;
  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <AppTheme>
        <KeyboardProvider>
          <RestsWhen resting={savesBattery}>
            <LeastHeight>
              <Stack screenOptions={{ headerShown: false, animation: isCalm ? 'none' : 'fade' }} />
            </LeastHeight>
          </RestsWhen>
          <DesktopLink />
          <MenuHost />
          <HintHost />
          <ToastsAboveSheets />
          <ScrollbarHost />
        </KeyboardProvider>
      </AppTheme>
    </GestureHandlerRootView>
  );
}
