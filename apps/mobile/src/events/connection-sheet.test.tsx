import { act, fireEvent, screen } from '@testing-library/react-native';
import { SheetManager } from 'react-native-actions-sheet';

import { installFakeHub } from '@/testing/fake-hub';
import { changeNetwork } from '@/testing/fake-network';
import { FakeSocket } from '@/testing/fake-socket';
import { renderWithHub } from '@/testing/render-with-hub';

const hub = installFakeHub();

async function open() {
  renderWithHub(hub, <></>);
  await hub.connect();
  hub.disconnect();
  act(() => void SheetManager.show('connection-sheet'));
  await screen.findByText('Try again now');
}

test('names the cause and tries again at once', async () => {
  await open();
  expect(screen.getByText('No connection to the hub')).toBeOnTheScreen();
  expect(screen.getByText(/Check that Tailscale is on/)).toBeOnTheScreen();
  const attempts = FakeSocket.opened.length;
  fireEvent.press(screen.getByRole('button', { name: 'Try again now' }));
  expect(FakeSocket.opened).toHaveLength(attempts + 1);
  await hub.connect();
  expect(await screen.findByText('The hub answers again.')).toBeOnTheScreen();
});

test('says when it is the device that has no network', async () => {
  await open();
  changeNetwork('NONE');
  expect(await screen.findByText(/Turn on Wi-Fi or mobile data/)).toBeOnTheScreen();
  changeNetwork('WIFI');
});
