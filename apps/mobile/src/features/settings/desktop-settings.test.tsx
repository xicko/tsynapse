import type { Node, WithheldCapability } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { DesktopSettings } from './desktop-settings';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const button = (name: string) => screen.getByRole('switch', { name });

function computer(id: string, withheldCapabilities: readonly WithheldCapability[] = []): Node {
  return {
    id,
    name: `${id}.example.ts.net`,
    displayName: id,
    os: 'linux',
    arch: 'amd64',
    version: '0.1.0',
    capabilities: ['battery'],
    withheldCapabilities,
    connected: true,
    connectedAt: '2026-01-02T03:04:05Z',
  };
}

beforeEach(() => {
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'desk',
    deviceName: 'desk',
  });
});

async function open(state: Parameters<typeof shell.show>[0] = {}) {
  renderWithHub(hub, <DesktopSettings />);
  await shell.show(state);
}

test('nothing of the desktop app shows in a browser', () => {
  shell.leave();
  renderWithHub(hub, <DesktopSettings />);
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
      status: { state: 'linked', device: 'hub', capabilities: ['battery', 'wake'] },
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

test('what the hub does not use says why, until the hub trusts this computer', async () => {
  const reason = 'TSYN_TRUSTED_NODES has neither adb:desk nor adb:desk.example.ts.net';
  const other = { capability: 'terminal', reason: 'about another computer' } as const;
  hub.answer('get', '/nodes', {
    items: [computer('server', [other]), computer('desk', [{ capability: 'adb', reason }])],
  });
  const status = { state: 'linked', device: 'hub', capabilities: ['battery', 'adb'] } as const;
  await open({ nodeReport: { status, missing: [] } });
  expect(
    await screen.findByText(`The hub does not use: phone control over adb. ${reason}`),
  ).toBeOnTheScreen();
  expect(screen.queryByText(/another computer/)).toBeNull();

  await hub.connect();
  hub.answer('get', '/nodes', { items: [computer('desk')] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'desk' } });
  await waitFor(() => expect(screen.queryByText(/TSYN_TRUSTED_NODES/)).not.toBeOnTheScreen());
  expect(
    screen.getByText('Connected. Offers battery level, phone control over adb.'),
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
