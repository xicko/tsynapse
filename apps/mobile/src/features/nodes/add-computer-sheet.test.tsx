import { fireEvent, screen } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { NodesScreen } from './nodes-screen';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const hub = installFakeHub();
const commands = { unix: 'fetch | sh', windows: 'fetch { run }' };

async function open() {
  hub.answer('get', '/nodes', { items: [] });
  renderWithHub(hub, <NodesScreen />);
  fireEvent.press(await screen.findByRole('button', { name: 'Add a computer' }));
}

test('shows the command of each system and copies it', async () => {
  hub.answer('get', '/install-commands', commands);
  await open();
  expect(await screen.findByText(commands.unix)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'Windows' }));
  expect(screen.getByText(commands.windows)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Copy the command' }));
  expect(await screen.findByText('Command copied')).toBeOnTheScreen();
  expect(setStringAsync).toHaveBeenCalledWith(commands.windows);
});

test('adds the shell to the command only when it is chosen', async () => {
  hub.answer('get', '/install-commands', commands);
  await open();
  fireEvent.press(await screen.findByRole('switch', { name: /Offer its shell/ }));
  expect(screen.getByText(/--capabilities battery,wake,adb,power,terminal$/)).toBeOnTheScreen();
});

test('says why the hub has no command', async () => {
  hub.fail('get', '/install-commands', 409, {
    detail: 'this hub was opened at an address that only works on its own computer',
  });
  await open();
  expect(await screen.findByText('No command to show')).toBeOnTheScreen();
  expect(screen.getByText(/only works on its own computer/)).toBeOnTheScreen();
});
