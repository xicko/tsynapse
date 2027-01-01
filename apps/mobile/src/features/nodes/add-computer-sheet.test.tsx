import { act, fireEvent, screen } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { openSheet } from '@/sheets/open-sheet';
import { installFakeHub } from '@/testing/fake-hub';
import { adbNode } from '@/testing/open-shell-tab';
import { renderWithHub } from '@/testing/render-with-hub';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const hub = installFakeHub();
const commands = { unix: 'fetch | sh', windows: 'fetch { run }' };

async function open() {
  renderWithHub(hub, <></>);
  await act(async () => {
    void openSheet('add-computer-sheet');
    await Promise.resolve();
  });
}

test('shows the command of each system and copies it', async () => {
  hub.answer('get', '/install-commands', commands);
  await open();
  expect(await screen.findByText(commands.unix)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'Windows' }));
  expect(screen.getByText(commands.windows)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Copy the command' }));
  expect(await screen.findByRole('button', { name: 'Copied' })).toBeOnTheScreen();
  expect(setStringAsync).toHaveBeenCalledWith(commands.windows);
});

test('adds the shell to the command only when it is chosen', async () => {
  hub.answer('get', '/install-commands', commands);
  await open();
  fireEvent.press(await screen.findByRole('switch', { name: /Offer its shell/ }));
  expect(screen.getByText(/--capabilities battery,wake,adb,power,terminal$/)).toBeOnTheScreen();
});

test('offers the same as another computer, without what only fits that one', async () => {
  hub.answer('get', '/install-commands', commands);
  hub.answer('get', '/nodes', {
    items: [
      { ...adbNode, capabilities: ['battery', 'terminal', 'files', 'agent'] },
      { ...adbNode, id: 'plain', displayName: 'plain' },
    ],
  });
  hub.answer('get', '/agent-providers', {
    items: [
      {
        name: 'claude',
        nodeId: adbNode.id,
        version: '2.1.0',
        directories: ['/home/ann/code', '/srv/code'],
        plans: true,
        efforts: [],
        models: [],
        limits: [],
      },
    ],
    problems: [],
  });
  await open();
  fireEvent.press(await screen.findByRole('radio', { name: 'desk' }));
  expect(
    screen.getByText(/ battery,wake,adb,power,terminal,agent --agent-roots '~\/code'$/),
  ).toBeOnTheScreen();
  expect(screen.getByText(/It offers: shell, agents\./)).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: /Offer its shell/ })).not.toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'plain' })).not.toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'No other one' }));
  expect(await screen.findByText(commands.unix)).toBeOnTheScreen();
});

test('says why the hub has no command', async () => {
  hub.fail('get', '/install-commands', 409, {
    detail: 'this hub was opened at an address that only works on its own computer',
  });
  await open();
  expect(await screen.findByText('No command to show')).toBeOnTheScreen();
  expect(screen.getByText(/only works on its own computer/)).toBeOnTheScreen();
});
