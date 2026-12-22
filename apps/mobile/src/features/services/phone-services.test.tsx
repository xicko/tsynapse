import { act, screen, waitFor } from '@testing-library/react-native';
import { renderRouter } from 'expo-router/testing-library';

import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { loadAppBeforeTests } from '@/testing/load-app';

jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0 },
  getEnrolledLevelAsync: () => Promise.resolve(2),
  authenticateAsync: () => new Promise(() => undefined),
}));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();

loadAppBeforeTests();

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
});

const useSavedHub = () => act(() => useHubStore.getState().saveHubUrl(hub.url));

async function openApp() {
  const app = renderRouter('./src/app', { initialUrl: '/' });
  await act(() => jest.advanceTimersByTimeAsync(100));
  return app;
}

function openMessage(category: string) {
  phone.opened = { category };
  act(() => phone.openedListeners.forEach((listener) => listener()));
}

test('the services start with the app, but not before there is a hub', async () => {
  await openApp();
  expect(phone.calls).toEqual([]);
  useSavedHub();
  await waitFor(() => expect(phone.calls).toEqual(['start']));
});

test('a message that opened the app leads to its screen', async () => {
  useSavedHub();
  phone.opened = { category: 'files', fileId: 'file-1' };
  const app = await openApp();
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
  expect(phone.opened).toBeNull();
});

test.each([
  ['notification', '/notifications'],
  ['note', '/message'],
  ['jobs', '/crons'],
  ['files', '/storage'],
  ['broadcast', '/devices'],
  ['something new', '/devices'],
])('a %s message opened while the app runs leads to %s', async (category, path) => {
  useSavedHub();
  const app = await openApp();
  openMessage(category);
  await waitFor(() => expect(app.getPathname()).toBe(path));
});

test('a locked app opens the message after it was unlocked', async () => {
  useSavedHub();
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
  phone.opened = { category: 'jobs' };
  const app = await openApp();
  expect(screen.getByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
  expect(phone.opened).not.toBeNull();
  act(() => useLockStore.setState({ unlocked: true }));
  await waitFor(() => expect(app.getPathname()).toBe('/crons'));
});
