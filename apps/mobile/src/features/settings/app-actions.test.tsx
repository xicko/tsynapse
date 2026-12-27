import { fireEvent, screen } from '@testing-library/react-native';
import * as Expo from 'expo';
import { Linking } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { SettingsScreen } from './settings-screen';

jest.mock('expo', () => ({
  ...jest.requireActual<typeof Expo>('expo'),
  reloadAppAsync: jest.fn(() => Promise.resolve()),
}));

const hub = installFakeHub();

afterEach(() => jest.restoreAllMocks());

test('the app can be reloaded and its permissions opened while the hub fails', async () => {
  const openSettings = jest.spyOn(Linking, 'openSettings').mockResolvedValue();
  hub.fail('get', '/settings', 500, { detail: 'the database is away' });
  renderWithHub(hub, <SettingsScreen />);
  expect(await screen.findByText('The database is away.')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Permissions of this app' }));
  expect(openSettings).toHaveBeenCalledTimes(1);
  fireEvent.press(screen.getByRole('button', { name: 'Reload' }));
  expect(Expo.reloadAppAsync).toHaveBeenCalledTimes(1);
});
