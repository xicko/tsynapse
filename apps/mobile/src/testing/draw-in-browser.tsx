import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { tamaguiConfig } from '@tsynapse/ui';
import { act, type ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { TamaguiProvider } from 'tamagui';

import { layOutAt } from './browser-layout';
import { until, untilDrawn } from './turns';

const aboutPlainElements =
  /on a DOM element|event handler property|non-boolean attribute|cannot be a (child|descendant)/;

const insets = { top: 0, left: 0, right: 0, bottom: 0 };

export async function doing(work: () => void) {
  act(work);
  await untilDrawn();
}

export const whenDrawn = (selector: string) =>
  until(() => document.querySelector<HTMLElement>(selector), `Nothing matches ${selector}`);

export async function closing(work: () => void) {
  const upper = [...document.querySelectorAll('[role=dialog]')].at(-1);
  await doing(work);
  await until(() => !upper?.isConnected, 'The dialog did not close');
}

async function withoutComplaints(draw: () => Promise<void>) {
  const errors = jest.spyOn(console, 'error');
  await draw();
  const words = errors.mock.calls.map(([said, ...names]) =>
    names.map(String).reduce((text, name) => text.replace('%s', name), String(said)),
  );
  errors.mockRestore();
  const complaint = words.find((text) => aboutPlainElements.test(text));
  if (complaint) throw new Error(`A browser gets what it does not know. ${complaint}`);
}

export async function drawInBrowser(content: ReactNode, width = 1280, height = 800) {
  layOutAt(width, height);
  const host = document.createElement('div');
  document.body.append(host);
  const root = createRoot(host);
  const queryClient = new QueryClient();
  await withoutComplaints(() =>
    doing(() =>
      root.render(
        <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
          <SafeAreaProvider initialMetrics={{ frame: { x: 0, y: 0, width, height }, insets }}>
            <QueryClientProvider client={queryClient}>{content}</QueryClientProvider>
          </SafeAreaProvider>
        </TamaguiProvider>,
      ),
    ),
  );
  return async () => {
    await doing(() => root.unmount());
    queryClient.clear();
    host.remove();
  };
}
