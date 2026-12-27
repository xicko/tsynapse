import { act, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { goTo } from './places';

jest.mock('./back-order', () => jest.requireActual<object>('./back-order.web'));

const hub = installFakeHub();

test('back in a window goes through the pages in the order in which they were open', async () => {
  const app = await openApp(hub, '/devices');
  const isAt = (path: string) => waitFor(() => expect(app.getPathname()).toBe(path));
  act(() => goTo('storage', '/devices'));
  await isAt('/storage');
  act(() => goTo('copied', '/storage'));
  await isAt('/copied');
  act(() => router.back());
  await isAt('/storage');
  act(() => router.back());
  await isAt('/devices');
});
