import { fireEvent, screen, within } from '@testing-library/react-native';
import { Linking } from 'react-native';

import type { DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { useHubStore } from '@/hub/hub-store';
import { storage, storageKeys } from '@/storage/storage';
import desktopState from '@/testing/desktop-state.json';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';
import { useThemeStore } from '@/theme/theme-store';

import { ThisDeviceScreen } from './this-device-screen';

const hub = installFakeHub();

test('the look of the app is chosen also while the hub is away', async () => {
  hub.reachable = false;
  renderWithHub(hub, <ThisDeviceScreen />);
  const theme = within(await screen.findByLabelText('Theme'));
  expect(theme.getByRole('radio', { name: 'System' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'Light' }));
  expect(screen.getByRole('radio', { name: 'Light' })).toBeChecked();
  expect(useThemeStore.getState().theme).toBe('light');
  expect(storage.getString(storageKeys.theme)).toBe('light');
});

test('the permissions of the app open while the hub is away', async () => {
  const openSettings = jest.spyOn(Linking, 'openSettings').mockResolvedValue();
  hub.reachable = false;
  renderWithHub(hub, <ThisDeviceScreen />);
  fireEvent.press(await screen.findByRole('button', { name: 'Permissions of this app' }));
  expect(openSettings).toHaveBeenCalledTimes(1);
  openSettings.mockRestore();
});
