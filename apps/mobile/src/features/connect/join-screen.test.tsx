import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { rememberPlace } from '@/hub/hub-places';
import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { answerConnect } from '@/testing/answer-connect';
import { installFakeHub } from '@/testing/fake-hub';
import { startApp } from '@/testing/open-app';

jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0 },
  getEnrolledLevelAsync: () => Promise.resolve(1),
  authenticateAsync: () => Promise.resolve({ success: false, error: 'user_cancel' }),
}));

const hub = installFakeHub();
const hubUrl = () => useHubStore.getState().hubUrl;
const link = (address: string) => `/connect?hub=${encodeURIComponent(address)}`;
const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));

beforeEach(() => jest.useFakeTimers());
afterEach(() => {
  jest.restoreAllMocks();
  Reflect.deleteProperty(globalThis, 'location');
  Reflect.deleteProperty(navigator, 'userAgent');
  jest.useRealTimers();
});

test('a scanned code connects only after a press', async () => {
  answerConnect(hub);
  const app = await startApp(link(hub.url));
  expect(screen.getByText(hub.url)).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(5_000));
  expect(hub.requests).toHaveLength(0);
  expect(hubUrl()).toBeNull();
  press('Connect');
  await waitFor(() => expect(hubUrl()).toBe(hub.url));
  await waitFor(() => expect(app.getPathname()).not.toBe('/connect'));
});

test('a code never replaces the hub in use without a question', async () => {
  act(() => useHubStore.getState().saveHubUrl('http://first.test:7420'));
  const app = await startApp(link(hub.url));
  expect(screen.getByText('Use another hub?')).toBeOnTheScreen();
  expect(screen.getByText(/uses http:\/\/first\.test:7420 now/)).toBeOnTheScreen();
  press('Keep the current hub');
  await waitFor(() => expect(app.getPathname()).not.toBe('/connect'));
  expect(hubUrl()).toBe('http://first.test:7420');
});

test.each([
  ['Cancel', 'http://first.test:7420'],
  ['It is another hub', hub.url],
  ['Take along', hub.url],
])('the same hub at an address it never named asks once, and %s leads to %s', async (name, end) => {
  answerConnect(hub);
  act(() => useHubStore.getState().saveHubUrl('http://first.test:7420'));
  rememberPlace('http://first.test:7420', 'hub-1');
  await startApp(link(hub.url));
  press('Connect');
  const question = within(await screen.findByTestId('confirm-sheet'));
  expect(question.getByText('Is this your hub at a new address?')).toBeOnTheScreen();
  expect(question.getByText(new RegExp(`The hub at ${hub.url} says`))).toBeOnTheScreen();
  expect(hubUrl()).toBe('http://first.test:7420');
  fireEvent.press(question.getByRole('button', { name }));
  await waitFor(() => expect(screen.queryByTestId('confirm-sheet')).toBeNull());
  await waitFor(() => expect(hubUrl()).toBe(end));
});

test('the code of the hub in use just opens the app', async () => {
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  const app = await startApp(link(hub.url));
  await waitFor(() => expect(app.getPathname()).not.toBe('/connect'));
});

test('an address that does not answer is not saved', async () => {
  hub.reachable = false;
  await startApp(link(hub.url));
  press('Connect');
  expect(await screen.findByText(/The hub did not answer/)).toBeOnTheScreen();
  expect(hubUrl()).toBeNull();
});

test.each([
  '/connect',
  link(''),
  link('javascript:alert(1)'),
  link('http://user:password@hub.test'),
  '/connect?hub=http://a.test&hub=http://b.test',
])('%s offers nothing to connect to', async (address) => {
  await startApp(address);
  expect(screen.getByText('This link names no hub')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();
});

test('behind the lock a code says and changes nothing', async () => {
  act(() => {
    useHubStore.getState().saveHubUrl('http://first.test:7420');
    useLockStore.setState({ lockEnabled: true, unlocked: false });
  });
  await startApp(link(hub.url));
  expect(screen.getByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
  expect(screen.queryByText(hub.url)).toBeNull();
});

test('the page of the hub on a phone leads into the app', async () => {
  jest.replaceProperty(Platform, 'OS', 'web');
  const assign = jest.fn();
  Object.assign(globalThis, { location: { origin: hub.url, assign } });
  Object.defineProperty(navigator, 'userAgent', {
    value: 'Mozilla/5.0 (Linux; Android 16)',
    configurable: true,
  });
  await startApp(link('http://other.test:7420'));
  press('Open in the app');
  expect(assign).toHaveBeenCalledWith(`tsynapse://connect?hub=${encodeURIComponent(hub.url)}`);
});
