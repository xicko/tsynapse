import { render } from '@testing-library/react-native';
import type { ReactElement } from 'react';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { TamaguiProvider } from 'tamagui';

import { tamaguiConfig } from '../theme/tamagui.config';

const metrics = {
  frame: { x: 0, y: 0, width: 390, height: 844 },
  insets: { top: 47, left: 0, right: 0, bottom: 34 },
};

export function renderThemed(element: ReactElement) {
  return render(
    <SafeAreaProvider initialMetrics={metrics}>
      <TamaguiProvider config={tamaguiConfig} defaultTheme="dark">
        {element}
      </TamaguiProvider>
    </SafeAreaProvider>,
  );
}
