import type { Notification } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { NotificationsScreen } from './notifications-screen';

const hub = installFakeHub();
const now = new Date(2026, 11, 27, 9, 20);
const at = (day: number, ...time: number[]) => new Date(2026, 11, day, ...time).toISOString();

const sent = (title: string, postedAt: string): Notification => ({
  ...{ id: title, title, body: '', postedAt, deviceId: 'phone', platform: 'android' },
  ...{ appId: 'com.example.chat', appName: 'Example Chat' },
});

const stored = [
  sent('This morning', at(27, 0, 0)),
  sent('Last of the evening', at(26, 23, 59, 59, 999)),
  sent('First of the day', at(26, 0, 0)),
  sent('The day before', at(25, 23, 59, 59, 999)),
];

beforeEach(() => {
  jest.useFakeTimers({ now });
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'My phone', config: { character: 'penguin' } }),
    ],
  });
  hub.answer('get', '/notifications', ({ query: { since = '', until = at(31) } }) => ({
    items: stored.filter(({ postedAt }) => postedAt >= since && postedAt <= until),
  }));
});

afterEach(() => jest.useRealTimers());

const button = (name: string) => screen.getByRole('button', { name });
const titles = () => stored.map(({ id }) => id).filter((title) => screen.queryByText(title));

async function openFilters() {
  renderWithHub(hub, <NotificationsScreen />);
  await screen.findByText('This morning');
  fireEvent.press(button('Filter'));
  await screen.findByRole('button', { name: 'Apply' });
}

async function apply() {
  fireEvent.press(button('Apply'));
  await sheetToClose('Apply');
}

test('a range finds exactly what is inside of it, and is taken away above the list', async () => {
  await openFilters();
  fireEvent.press(button('Time range, from: Any time'));
  fireEvent.press(await screen.findByRole('togglebutton', { name: 'Yesterday' }));
  await sheetToClose('Done');
  await apply();
  await waitFor(() => expect(titles()).toEqual(['Last of the evening', 'First of the day']));
  fireEvent.press(button('Remove filter Yesterday'));
  await waitFor(() => expect(titles()).toHaveLength(stored.length));
});

test('a device shows its character in the filter and above the list', async () => {
  const faces = () => screen.queryAllByTestId('face of penguin', { includeHiddenElements: true });
  await openFilters();
  expect(faces()).toHaveLength(1);
  fireEvent.press(screen.getByRole('checkbox', { name: 'My phone' }));
  await apply();
  await screen.findByRole('button', { name: 'Remove filter Device: My phone' });
  expect(faces()).toHaveLength(1);
});
