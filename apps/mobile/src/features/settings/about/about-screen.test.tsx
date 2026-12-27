import { fireEvent, screen } from '@testing-library/react-native';
import * as Expo from 'expo';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { renderWithHub } from '@/testing/render-with-hub';

import { AboutScreen } from './about-screen';

jest.mock('expo', () => ({
  ...jest.requireActual<typeof Expo>('expo'),
  reloadAppAsync: jest.fn(() => Promise.resolve()),
}));

const hub = installFakeHub();

test('the app can be reloaded while the hub fails', async () => {
  hub.reachable = false;
  renderWithHub(hub, <AboutScreen />);
  fireEvent.press(await screen.findByRole('button', { name: 'Reload' }));
  expect(Expo.reloadAppAsync).toHaveBeenCalledTimes(1);
});

test('the page says when the version of the hub did not load', async () => {
  hub.fail('get', '/hub/status', 500);
  await openApp(hub, '/settings/about');
  expect(await screen.findByText(/^Did not load: .*version of the hub/)).toBeOnTheScreen();
});
