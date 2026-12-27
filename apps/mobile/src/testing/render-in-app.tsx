import { render } from '@testing-library/react-native';
import { ToastHost } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { AppTheme } from '@/theme/app-theme';

const screenMetrics = {
  frame: { x: 0, y: 0, width: 390, height: 844 },
  insets: { top: 47, left: 0, right: 0, bottom: 34 },
};

const inApp = (children: ReactNode) => (
  <GestureHandlerRootView>
    <SafeAreaProvider initialMetrics={screenMetrics}>
      <AppTheme>
        {children}
        <ToastHost />
      </AppTheme>
    </SafeAreaProvider>
  </GestureHandlerRootView>
);

export function renderInApp(children: ReactNode) {
  const { rerender, ...rendered } = render(inApp(children));
  return { ...rendered, rerender: (next: ReactNode) => rerender(inApp(next)) };
}
