import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { rootIs } from '@/testing/phone-states';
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
  fireEvent.press(screen.getByRole('button', { name: 'App info' }));
  expect(step(mirror, 'to do')).toBeOnTheScreen();
  change({ mirrorAllowed: true });
  await lookAgain();
  expect(step(mirror, 'done')).toBeOnTheScreen();

  fireEvent.press(screen.getByRole('button', { name: 'Allow it' }));
  change({ batteryUnrestricted: true });
  await lookAgain();
  expect(step(battery, 'done')).toBeOnTheScreen();
  expect(screen.getByTestId('quiet cat looksAround', { includeHiddenElements: true })).toBeTruthy();
  expect(phone.calls).toEqual(
    expect.arrayContaining(['mirror settings', 'app info', 'battery question']),
  );

  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  app.unmount();
  change(nothingAllowed);
  expect((await openApp(hub, '/')).getPathname()).toBe('/devices');
});

test('a phone that hides one-time codes has a step more', async () => {
  const codes = 'Send one-time codes';
  change({ oneTimeCodesHidden: true, missesOneTimeCodes: true });
  await openApp(hub, '/');
  expect(await screen.findByLabelText(`${codes}: to do`)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Show how' })).toBeEnabled();
  change({ oneTimeCodesHidden: false, missesOneTimeCodes: false });
  await lookAgain();
  expect(step(codes, 'done')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Start' })).toBeEnabled();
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

describe('on a phone with root', () => {
  const root = 'Let root do all of this';

  test('one yes does all steps without the settings of Android', async () => {
    change({ ...nothingAllowed, root: rootIs('off') });
    const app = await openApp(hub, '/');
    fireEvent.press(await screen.findByRole('button', { name: `About ${root}` }));
    expect(await screen.findByText(/^It changes no other app/)).toBeOnTheScreen();
    expect(phone.rootCalls).toEqual([]);
    fireEvent.press(screen.getByRole('button', { name: 'Use root' }));
    await waitFor(() => expect(step(root, 'done')).toBeOnTheScreen());
    for (const title of [messages, mirror, battery]) expect(step(title, 'done')).toBeOnTheScreen();
    expect(phone.rootCalls).toEqual(['turn on']);
    expect(phone.calls.filter((call) => call !== 'start')).toEqual([]);
    fireEvent.press(screen.getByRole('button', { name: 'Start' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  });

  test('a no of the root app leaves the steps without root', async () => {
    phone.root = () => Promise.resolve('refused');
    change({ ...nothingAllowed, root: rootIs('off') });
    await openApp(hub, '/');
    fireEvent.press(await screen.findByRole('button', { name: 'Use root' }));
    expect(await screen.findByText(/Root was not allowed, so nothing changed/)).toBeOnTheScreen();
    expect(step(root, 'to do')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Allow notifications' }));
    await waitFor(() => expect(step(messages, 'done')).toBeOnTheScreen());
    expect(screen.getByRole('button', { name: 'Not now' })).toBeEnabled();
  });

  test('root is offered once even when Android allows everything already', async () => {
    change({ root: rootIs('off') });
    const app = await openApp(hub, '/');
    expect(app.getPathname()).toBe('/setup');
    fireEvent.press(await screen.findByRole('button', { name: 'Not now' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  });
});
