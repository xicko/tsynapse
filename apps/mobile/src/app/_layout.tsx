import '@/desktop/older-webkit';

import { HintHost, MenuHost, RestsWhen, ScrollbarHost } from '@tsynapse/ui';
import { ToastsAboveSheets } from '@tsynapse/ui/sheets';
import { Stack } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { useEffect, type ReactElement } from 'react';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { KeyboardProvider } from 'react-native-keyboard-controller';
import { useReducedMotion } from 'react-native-reanimated';

import { AppErrorBoundary } from '@/components/app-error-boundary';
import { DesktopLink } from '@/desktop/desktop-link';
import { useLanguageOfPhone } from '@/language/use-language-of-phone';
import { LeastHeight } from '@/navigation/least-height';
import { Guard } from '@/page/guard';
import { AppTheme } from '@/theme/app-theme';
import { useBatterySaver } from '@/theme/battery-saver';
import { useAppFonts } from '@/theme/use-app-fonts';

void SplashScreen.preventAutoHideAsync();

function guarded({ children }: { readonly children: ReactElement }) {
  return <Guard instead={AppErrorBoundary}>{children}</Guard>;
}

export default function RootLayout() {
  const fontsReady = useAppFonts();
  const isCalm = useReducedMotion();
  const savesBattery = useBatterySaver();
  useLanguageOfPhone();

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
              <Stack
                screenOptions={{ headerShown: false, animation: isCalm ? 'none' : 'fade' }}
                screenLayout={guarded}
              />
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
