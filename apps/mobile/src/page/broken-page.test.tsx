import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { redirectSystemPath } from '@/app/+native-intent';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { installFakeAppState } from '@/testing/fake-app-state';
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
const appState = installFakeAppState();
const startsAt = (path: string) => redirectSystemPath?.({ path, initial: true });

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

describe('the start after the app ended', () => {
  test('within some seconds after a page opened is on the devices', async () => {
    await agents.open('/message');
    expect(startsAt('tsynapse://agents')).toBe('/devices');
  });

  test('later is where it was asked for', async () => {
    await agents.open('/message');
    act(() => jest.advanceTimersByTime(9_000));
    expect(startsAt('tsynapse://agents')).toBe('/devices');
    act(() => jest.advanceTimersByTime(1_000));
    expect(startsAt('tsynapse://agents')).toBe('tsynapse://agents');
  });

  test('from outside, soon after a page opened, is where it was asked for too', async () => {
    await agents.open('/message');
    appState.change('background');
    expect(startsAt('tsynapse://agents')).toBe('tsynapse://agents');
  });
});
