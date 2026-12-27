import { fireEvent, screen, within } from '@testing-library/react-native';

import { storage, storageKeys } from '@/storage/storage';
import { installFakeHub } from '@/testing/fake-hub';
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
