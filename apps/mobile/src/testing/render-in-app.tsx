import { render } from '@testing-library/react-native';
import { ToastHost } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { AppTheme } from '@/theme/app-theme';

const screenMetrics = {
  frame: { x: 0, y: 0, width: 390, height: 844 },
  insets: { top: 47, left: 0, right: 0, bottom: 34 },
};

export function renderInApp(children: ReactNode) {
  return render(
    <SafeAreaProvider initialMetrics={screenMetrics}>
      <AppTheme>
        {children}
        <ToastHost />
      </AppTheme>
    </SafeAreaProvider>,
  );
}
