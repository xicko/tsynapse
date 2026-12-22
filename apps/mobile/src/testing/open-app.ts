import { act } from '@testing-library/react-native';
import { getMockContext, renderRouter } from 'expo-router/testing-library';

import { useHubStore } from '@/hub/hub-store';

import type { FakeHub } from './fake-hub';

const routesPath = './src/app';
const routes = getMockContext(routesPath);

for (const route of routes.keys()) routes(route);

export async function startApp(initialUrl = '/') {
  const app = renderRouter(routesPath, { initialUrl });
  await act(() => jest.advanceTimersByTimeAsync(100));
  return app;
}

export function openApp(hub: FakeHub, initialUrl: string) {
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  return startApp(initialUrl);
}
