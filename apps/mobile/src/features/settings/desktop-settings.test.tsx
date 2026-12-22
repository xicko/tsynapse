import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeShell } from '@/testing/fake-shell';
import { createGate } from '@/testing/gate';
import { renderInApp } from '@/testing/render-in-app';

import { DesktopSettings } from './desktop-settings';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const shell = installFakeShell();
const button = (name: string) => screen.getByRole('switch', { name });

async function open(state: Parameters<typeof shell.show>[0] = {}) {
  renderInApp(<DesktopSettings />);
  await shell.show(state);
}

test('nothing of the desktop app shows in a browser', () => {
  shell.leave();
  renderInApp(<DesktopSettings />);
  expect(screen.queryAllByRole('switch')).toEqual([]);
});

test('a shell and agents are off, and their text says what they allow', async () => {
  await open();
  expect(button('Shell on this computer')).not.toBeChecked();
  expect(button('Agents on this computer')).not.toBeChecked();
  expect(
    screen.getByText(/open a shell on this computer and run any command as you/),
  ).toBeOnTheScreen();
  expect(screen.getByText(/can read and change their files and run commands/)).toBeOnTheScreen();
});

test('a shell stays off when the question of the system is answered with no', async () => {
  await open();
  shell.calls.setTerminal.mockImplementation(() => Promise.resolve());
  fireEvent.press(button('Shell on this computer'));
  await waitFor(() => expect(shell.calls.setTerminal).toHaveBeenCalledWith(true));
  await waitFor(() => expect(button('Shell on this computer')).not.toBeBusy());
  expect(button('Shell on this computer')).not.toBeChecked();
});

test('a switch cannot be pressed twice while it changes', async () => {
  const gate = createGate();
  await open();
  shell.calls.setStartAtLogin.mockImplementation(async () => {
    await gate.pass();
  });
  fireEvent.press(button('Start at login'));
  fireEvent.press(button('Start at login'));
  expect(button('Start at login')).toBeBusy();
  await act(async () => {
    gate.open();
    await Promise.resolve();
  });
  await waitFor(() => expect(button('Start at login')).not.toBeBusy());
  expect(shell.calls.setStartAtLogin).toHaveBeenCalledTimes(1);
});

test('what the system refuses is said', async () => {
  shell.refuse('setAgent', 'choose a folder for agents first');
  await open();
  fireEvent.press(button('Agents on this computer'));
  expect(await screen.findByText('choose a folder for agents first')).toBeOnTheScreen();
});

test('folders for agents are added and removed', async () => {
  await open({ agentFolders: ['/work/one'] });
  fireEvent.press(screen.getByText('Add a folder for agents'));
  await shell.show({ agentFolders: ['/work/one', '/work/new'] });
  fireEvent.press(screen.getByRole('button', { name: 'Remove /work/one' }));
  await waitFor(() => expect(shell.calls.removeAgentFolder).toHaveBeenCalledWith('/work/one'));
  expect(shell.calls.addAgentFolder).toHaveBeenCalledTimes(1);
});

test('the state of the node is told in words', async () => {
  await open({
    nodeReport: {
      status: { state: 'linked', capabilities: ['battery', 'wake'] },
      missing: [{ capability: 'adb', reason: 'adb was not found' }],
    },
  });
  expect(screen.getByText('Connected. Offers battery level, waking devices.')).toBeOnTheScreen();
  expect(screen.getByText(/phone control over adb. adb was not found/)).toBeOnTheScreen();
  await shell.show({
    nodeReport: { status: { state: 'stopped', reason: 'no luck', retrySeconds: 4 }, missing: [] },
  });
  expect(screen.getByText('Stopped, starts again in 4 s. no luck')).toBeOnTheScreen();
  await shell.show({ node: false, nodeReport: { status: { state: 'off' }, missing: [] } });
  expect(screen.queryByRole('switch', { name: 'Shell on this computer' })).toBeNull();
});

test('what only a trusted computer may offer names the setting of the hub', async () => {
  await open({
    nodeReport: {
      status: { state: 'linked', capabilities: ['battery', 'wake'] },
      missing: [],
    },
  });
  expect(screen.queryByText(/TSYN_TRUSTED_NODES/)).toBeNull();
  await shell.show({
    nodeReport: {
      status: { state: 'linked', capabilities: ['battery', 'terminal', 'agent'] },
      missing: [],
    },
  });
  expect(
    screen.getByText(
      'Needs the trust of the hub: shell, agents. Its setting TSYN_TRUSTED_NODES must list this computer for terminal, agent.',
    ),
  ).toBeOnTheScreen();
});

test('updates are only offered by a build that can update itself', async () => {
  await open();
  expect(screen.queryByText('Look for an update')).toBeNull();
  await shell.show({ updates: true });
  shell.calls.checkForUpdate.mockResolvedValueOnce({ version: '2.0.0', notes: null });
  fireEvent.press(screen.getByText('Look for an update'));
  fireEvent.press(await screen.findByText('Install and start again'));
  await waitFor(() => expect(shell.calls.installUpdate).toHaveBeenCalledTimes(1));
  expect(screen.getByText('Version 2.0.0 is ready. This is version 1.2.3.')).toBeOnTheScreen();
});
