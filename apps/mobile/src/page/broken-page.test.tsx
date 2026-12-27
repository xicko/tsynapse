import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { storage, storageKeys } from '@/storage/storage';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

jest.mock('@/features/agents/overview/agents-screen', () => ({
  get AgentsScreen() {
    throw new TypeError('Intl.ListFormat is not a constructor');
  },
}));
jest.mock('@/features/agents/accounts/accounts-screen', () => ({
  AccountsScreen: () => {
    throw new Error('No accounts');
  },
}));

const agents = installFakeAgents();

beforeEach(() => resizeWindow(390));
afterEach(restoreWindow);

const bar = () => within(screen.getByTestId('tab-list'));

test('a page whose file throws says so, and the bar leads to the others', async () => {
  const app = await agents.open('/agents');
  expect(screen.getByText('This page stopped working')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Details' }));
  expect(screen.getByText('Intl.ListFormat is not a constructor')).toBeOnTheScreen();
  fireEvent.press(bar().getByRole('tab', { name: 'Devices' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  expect(screen.queryByText('This page stopped working')).toBeNull();
});

test('a page above the bar that throws while it draws keeps its way back', async () => {
  const app = await agents.open('/agents/limits');
  expect(screen.getByText('This page stopped working')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Back' }));
  await waitFor(() => expect(app.getPathname()).toBe('/agents'));
});

test('a page that opened counts as safe after ten seconds', async () => {
  await agents.open('/message');
  expect(storage.contains(storageKeys.opening)).toBe(true);
  act(() => jest.advanceTimersByTime(10_000));
  expect(storage.contains(storageKeys.opening)).toBe(false);
});
