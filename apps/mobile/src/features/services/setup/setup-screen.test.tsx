import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const messages = 'Show messages of your devices';
const mirror = 'Send the notifications of this phone';
const battery = 'Keep working while the phone sleeps';
const step = (title: string, is: 'done' | 'to do') => screen.getByLabelText(`${title}: ${is}`);

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
  hub.answer('get', '/devices', { items: [] });
});

const change = (next: Partial<typeof phone.state>) => {
  phone.state = { ...phone.state, ...next };
};
const nothingAllowed = {
  notificationsAllowed: false,
  mirrorAllowed: false,
  batteryUnrestricted: false,
};
const lookAgain = () => act(() => jest.advanceTimersByTimeAsync(5_100));

test('a new phone is led through the permissions once', async () => {
  change(nothingAllowed);
  const app = await openApp(hub, '/');
  expect(app.getPathname()).toBe('/setup');
  fireEvent.press(await screen.findByRole('button', { name: 'Allow notifications' }));
  await waitFor(() => expect(step(messages, 'done')).toBeOnTheScreen());

  expect(screen.queryByText(/restricted setting/)).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Open the list' }));
  fireEvent.press(screen.getByRole('button', { name: 'App Info' }));
  expect(step(mirror, 'to do')).toBeOnTheScreen();
  change({ mirrorAllowed: true });
  await lookAgain();
  expect(step(mirror, 'done')).toBeOnTheScreen();

  fireEvent.press(screen.getByRole('button', { name: 'Allow it' }));
  change({ batteryUnrestricted: true });
  await lookAgain();
  expect(step(battery, 'done')).toBeOnTheScreen();
  expect(phone.calls).toEqual(
    expect.arrayContaining(['mirror settings', 'app info', 'battery question']),
  );

  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  app.unmount();
  change(nothingAllowed);
  expect((await openApp(hub, '/')).getPathname()).toBe('/devices');
});

test('all of it can wait', async () => {
  change(nothingAllowed);
  const app = await openApp(hub, '/');
  fireEvent.press(await screen.findByRole('button', { name: 'Not now' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  app.unmount();
  expect((await openApp(hub, '/')).getPathname()).toBe('/devices');
});

test('a phone that allows everything already goes straight on', async () => {
  const app = await openApp(hub, '/');
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  expect(screen.queryByText(messages)).toBeNull();
});
