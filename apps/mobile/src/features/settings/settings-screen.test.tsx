import { fireEvent, screen, within } from '@testing-library/react-native';

import type { DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { useHubStore } from '@/hub/hub-store';
import { storage, storageKeys } from '@/storage/storage';
import desktopState from '@/testing/desktop-state.json';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';
import { useThemeStore } from '@/theme/theme-store';

import { SettingsScreen } from './settings-screen';

const hub = installFakeHub();

test('the look of the app is chosen also while the hub is away', async () => {
  hub.reachable = false;
  renderWithHub(hub, <SettingsScreen />);
  const theme = within(await screen.findByLabelText('Theme'));
  expect(theme.getByRole('radio', { name: 'System' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'Light' }));
  expect(screen.getByRole('radio', { name: 'Light' })).toBeChecked();
  expect(useThemeStore.getState().theme).toBe('light');
  expect(storage.getString(storageKeys.theme)).toBe('light');
});

test('the hub address changes only after the new one was checked', async () => {
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  await open();
  fireEvent.press(screen.getByText('Change hub address'));
  const field = await screen.findByLabelText('Hub address');

  hub.reachable = false;
  fireEvent.changeText(field, 'other');
  fireEvent.press(screen.getByText('Check and use'));
  expect(await screen.findByText(/did not answer/)).toBeOnTheScreen();
  expect(useHubStore.getState().hubUrl).toBe(hub.url);

  hub.reachable = true;
  fireEvent.press(screen.getByText('Check and use'));
  await waitFor(() => expect(useHubStore.getState().hubUrl).toBe('http://other:7420'));
  expect(storage.getString(storageKeys.hubUrl)).toBe('http://other:7420');
});

test('a computer where agents work changes its hub only after a yes', async () => {
  const state = { ...(desktopState as DesktopState), node: true, agent: true };
  act(() => {
    useDesktopStore.setState({ state });
    useHubStore.getState().saveHubUrl(hub.url);
  });
  await open();
  fireEvent.press(screen.getByText('Change hub address'));
  fireEvent.changeText(await screen.findByLabelText('Hub address'), 'other');
  fireEvent.press(screen.getByText('Check and use'));
  expect(await screen.findByText('Use another hub?')).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Cancel'));
  await waitFor(() => expect(screen.queryByText('Use another hub?')).not.toBeOnTheScreen());
  expect(useHubStore.getState().hubUrl).toBe(hub.url);
  fireEvent.press(screen.getByText('Check and use'));
  await screen.findByText('Use another hub?');
  fireEvent.press(within(screen.getByTestId('confirm-sheet')).getByText('Change hub'));
  await waitFor(() => expect(useHubStore.getState().hubUrl).toBe('http://other:7420'));
  act(() => useDesktopStore.setState({ state: undefined }));
});
