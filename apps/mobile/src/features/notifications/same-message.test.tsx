import type { Notification } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { notificationRows } from './notification-days';
import { NotificationsScreen } from './notifications-screen';
import { oncePerMessage } from './same-message';

const hub = installFakeHub();
const places = [
  { id: '3', deviceId: 'phone', appId: 'com.example.chat' },
  { id: '2', deviceId: 'phone', appId: 'org.sample.torch' },
  { id: '1', deviceId: 'tablet', appId: 'com.example.chat' },
] as const;

const shownEverywhere = (group: string, original = '1'): readonly Notification[] =>
  places.map(({ id, ...place }) => ({
    ...place,
    id: group + id,
    platform: 'android',
    appName: 'Example Chat',
    title: 'Ann',
    body: `Body ${group}`,
    postedAt: '2026-01-02T03:04:05Z',
    ...(id === original ? {} : { copyOf: group + original }),
    alsoOn: places
      .filter((other) => other.id !== id)
      .map((other) => ({ ...other, id: group + other.id })),
  }));

const idsOf = (list: readonly Notification[]) => oncePerMessage(list).map(({ id }) => id);

test('a message is listed once, as the first one when it is loaded', () => {
  expect(idsOf(shownEverywhere('a'))).toEqual(['a1']);
  expect(idsOf(shownEverywhere('a').slice(0, 2))).toEqual(['a3']);
  expect(idsOf([...shownEverywhere('b'), ...shownEverywhere('a')])).toEqual(['b1', 'a1']);
});

test('a chat stays folded whichever phone was first', () => {
  const list = oncePerMessage([...shownEverywhere('b', '3'), ...shownEverywhere('a', '1')]);
  const rows = notificationRows(list, new Set(), Date.now());
  expect(rows).toHaveLength(2);
  expect(rows[1]).toMatchObject({ folded: ['a1'] });
});

test('the row names its devices, and deleting takes every copy', async () => {
  jest.useFakeTimers();
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'My phone' }),
      createDevice({ id: 'tablet', displayName: 'Tablet', os: 'ios' }),
    ],
  });
  hub.answer('get', '/notifications', { items: shownEverywhere('a') });
  hub.answer('post', '/notification-deletions', undefined);
  renderWithHub(hub, <NotificationsScreen />);
  expect(await screen.findByText('Example Chat · Tablet, My phone')).toBeOnTheScreen();
  expect(screen.getAllByText('Ann')).toHaveLength(1);
  fireEvent(screen.getByRole('button', { name: /Ann/ }), 'accessibilityAction', {
    nativeEvent: { actionName: 'delete' },
  });
  expect(await screen.findByText('Notification deleted')).toBeOnTheScreen();
  expect(screen.queryByText('Ann')).toBeNull();
  await act(() => jest.advanceTimersByTimeAsync(6_000));
  await waitFor(() =>
    expect(hub.requests.find(({ path }) => path === '/notification-deletions')?.body).toEqual({
      notificationIds: ['a1', 'a3', 'a2'],
    }),
  );
  jest.useRealTimers();
});
