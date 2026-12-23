import type { Notification } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { timeToAct } from '@tsynapse/ui';
import { act } from 'react';
import { BackHandler } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { NotificationsScreen } from './notifications-screen';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useIsFocused: () => true,
}));

const hub = installFakeHub();

const mirrored = (id: string, title: string): Notification => ({
  id,
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  appName: 'Example Chat',
  title,
  body: `Body ${id}`,
  postedAt: '2026-01-02T03:04:05Z',
});

beforeEach(() => {
  jest.useFakeTimers();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/notifications', {
    items: [
      mirrored('5', 'Ann'),
      mirrored('4', 'Ann'),
      mirrored('3', 'Bob'),
      mirrored('2', 'Eve'),
      mirrored('1', 'Joe'),
    ],
  });
  hub.answer('delete', '/notifications/{notificationId}', undefined);
  hub.answer('post', '/notification-deletions', undefined);
});

afterEach(() => jest.useRealTimers());

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const row = (name: string) => screen.getByRole('checkbox', { name: new RegExp(name) });
const deleted = () =>
  hub.requests.filter(({ method }) => method === 'DELETE').map(({ path }) => path.slice(-1));

const together = () =>
  hub.requests.filter(({ path }) => path === '/notification-deletions').map(({ body }) => body);

async function select(name: string) {
  await screen.findByText(name);
  fireEvent(button(new RegExp(name)), 'accessibilityAction', {
    nativeEvent: { actionName: 'choose' },
  });
  await screen.findByText(/ selected$/);
}

test('selects from the menu, then with a press, and deletes together', async () => {
  renderWithHub(hub, <NotificationsScreen />);
  await select('Ann');
  expect(screen.getByText('2 selected')).toBeOnTheScreen();
  expect(screen.queryByLabelText('Search notifications')).not.toBeOnTheScreen();
  fireEvent.press(row('Eve'));
  expect(screen.getByText('3 selected')).toBeOnTheScreen();
  expect(row('Eve')).toBeChecked();
  expect(row('Bob')).not.toBeChecked();
  fireEvent.press(button('Delete'));
  expect(await screen.findByText('3 notifications deleted')).toBeOnTheScreen();
  expect(screen.queryByText('Eve')).not.toBeOnTheScreen();
  expect(screen.getByLabelText('Search notifications')).toBeOnTheScreen();
  expect(deleted()).toEqual([]);
  act(() => jest.advanceTimersByTime(timeToAct));
  await waitFor(() => expect(together()).toEqual([{ notificationIds: ['5', '4', '2'] }]));
  expect(deleted()).toEqual([]);
});

test('an older hub deletes them one after the other', async () => {
  hub.fail('post', '/notification-deletions', 404);
  renderWithHub(hub, <NotificationsScreen />);
  await select('Ann');
  fireEvent.press(button('Delete'));
  await screen.findByText('2 notifications deleted');
  act(() => jest.advanceTimersByTime(timeToAct));
  await waitFor(() => expect(deleted()).toEqual(['5', '4']));
});

test('selects all, and the back button of the phone ends it', async () => {
  const listen = jest.spyOn(BackHandler, 'addEventListener');
  renderWithHub(hub, <NotificationsScreen />);
  await select('Joe');
  fireEvent.press(button('Select all'));
  expect(screen.getByText('5 selected')).toBeOnTheScreen();
  expect(button('Select all')).toBeDisabled();
  const goBack = listen.mock.calls.at(-1)?.[1] as (() => boolean) | undefined;
  act(() => expect(goBack?.()).toBe(true));
  expect(screen.queryByText('5 selected')).not.toBeOnTheScreen();
  expect(button(/Joe/)).toBeOnTheScreen();
});
