import { tamaguiConfig } from '@tsynapse/ui';
import { act, type ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { TamaguiProvider } from 'tamagui';

import { layOutAt } from './browser-layout';

const insets = { top: 0, left: 0, right: 0, bottom: 0 };

export async function doing(work: () => void) {
  act(work);
  await act(() => new Promise<void>((resolve) => setTimeout(resolve, 100)));
}

export async function drawInBrowser(content: ReactNode, width = 1280, height = 800) {
  layOutAt(width, height);
  const host = document.createElement('div');
  document.body.append(host);
  const root = createRoot(host);
  await doing(() =>
    root.render(
      <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
        <SafeAreaProvider initialMetrics={{ frame: { x: 0, y: 0, width, height }, insets }}>
          {content}
        </SafeAreaProvider>
      </TamaguiProvider>,
    ),
  );
  return async () => {
    await doing(() => root.unmount());
    host.remove();
  };
}
