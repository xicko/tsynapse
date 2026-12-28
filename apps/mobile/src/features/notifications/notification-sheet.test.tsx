import type { Notification } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const id = '0198c1a2-0000-7000-8000-000000000007';
const old: Notification = {
  id,
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  title: 'From last month',
  body: 'The whole text',
  postedAt: '2026-01-02T03:04:05Z',
};

beforeEach(() => {
  jest.useFakeTimers();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/notifications', { items: [] });
});

afterEach(() => jest.useRealTimers());

test('shows a notification that the list does not have, once', async () => {
  hub.answer('get', '/notifications/{notificationId}', old);
  const app = await openApp(hub, `/notifications?open=${id}`);
  expect(await screen.findByText('The whole text')).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/notifications');
  expect(app.getSearchParams()['open']).toBeUndefined();
  fireEvent.press(screen.getByRole('button', { name: 'Close' }));
  await waitFor(() => expect(screen.queryByText('The whole text')).not.toBeOnTheScreen());
});

test.each([404, 422])('a notification that answers %i is gone', async (status) => {
  hub.fail('get', '/notifications/{notificationId}', status);
  await openApp(hub, `/notifications?open=${id}`);
  expect(await screen.findByText('This notification no longer exists')).toBeOnTheScreen();
});

test('loads it again after the hub was away', async () => {
  hub.fail('get', '/notifications/{notificationId}', 500, { detail: 'the hub is starting' });
  await openApp(hub, `/notifications?open=${id}`);
  const failed = 'Could not load this notification';
  expect(await screen.findByText(failed, undefined, { timeout: 15_000 })).toBeOnTheScreen();
  hub.answer('get', '/notifications/{notificationId}', old);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('The whole text')).toBeOnTheScreen();
});
