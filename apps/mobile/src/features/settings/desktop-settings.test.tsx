import type { Node, WithheldCapability } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { DesktopSettings } from './desktop-settings';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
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
  sure.mockReset();
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'desk',
    deviceName: 'desk',
    hubId: '0198c1a2-0000-7000-8000-0000000000a1',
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

test('a shell and agents are off, and one line says what they allow', async () => {
  await open();
  expect(button('Shell')).not.toBeChecked();
  expect(button('Agents')).not.toBeChecked();
  expect(screen.getByText('Anyone on this hub can run any command')).toBeOnTheScreen();
  expect(screen.getByText('Agents work as you in the folders below')).toBeOnTheScreen();
});

test('a shell stays off when the question of the system is answered with no', async () => {
  await open();
  shell.calls.setTerminal.mockImplementation(() => Promise.resolve());
  fireEvent.press(button('Shell'));
  await waitFor(() => expect(shell.calls.setTerminal).toHaveBeenCalledWith(true));
  await waitFor(() => expect(button('Shell')).not.toBeBusy());
  expect(button('Shell')).not.toBeChecked();
});

test.each([
  ['Shell', 'setTerminal', 'Turn off the shell on this computer?'],
  ['Agents', 'setAgent', 'Turn off agents on this computer?'],
  ['Connect to the hub', 'setNode', 'Disconnect this computer?'],
] as const)('"%s" ends running work only after a yes', async (label, call, title) => {
  await open({ node: true, terminal: true, agent: true });
  sure.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
  fireEvent.press(button(label));
  await waitFor(() => expect(sure).toHaveBeenCalledWith(expect.objectContaining({ title })));
  expect(shell.calls[call]).not.toHaveBeenCalled();
  fireEvent.press(button(label));
  await waitFor(() => expect(shell.calls[call]).toHaveBeenCalledWith(false));
});

test('all files are shown only when that is on', async () => {
  await open();
  expect(button('Show all files')).not.toBeChecked();
  fireEvent.press(button('Show all files'));
  await waitFor(() => expect(shell.calls.setExplorer).toHaveBeenCalledWith(true));
});

test('folders are synced only when that is on, and the switch says what a deletion does', async () => {
  await open();
  expect(button('Sync folders')).not.toBeChecked();
  expect(screen.getByText('Not a backup. Deletions sync too')).toBeOnTheScreen();
  fireEvent.press(button('Sync folders'));
  await waitFor(() => expect(shell.calls.setFolders).toHaveBeenCalledWith(true));
});

test('a desktop app that cannot sync folders shows no switch for it', async () => {
  await open({ folders: undefined });
  expect(screen.queryByRole('switch', { name: 'Sync folders' })).not.toBeOnTheScreen();
  expect(button('Awake while working')).toBeOnTheScreen();
});

const paste = 'Paste when chosen';

test('the panel pastes only after a yes, and there is no switch where it cannot', async () => {
  await open();
  expect(button(paste)).not.toBeChecked();
  fireEvent.press(button(paste));
  await waitFor(() => expect(shell.calls.setPaste).toHaveBeenCalledWith(true));
  await shell.show({ canPaste: false });
  expect(screen.queryByRole('switch', { name: paste })).not.toBeOnTheScreen();
});

const mirror = 'Send notifications';

test.each(['windows', 'linux'])(
  'notifications of a %s computer are off until asked',
  async (system) => {
    await open({ system });
    expect(button(mirror)).not.toBeChecked();
    expect(screen.getByText('Also private messages and codes')).toBeOnTheScreen();
    fireEvent.press(button(mirror));
    await waitFor(() => expect(shell.calls.setMirror).toHaveBeenCalledWith(true));
  },
);

test('notifications stay off when Windows does not show them to the app', async () => {
  shell.refuse('setMirror', 'Windows does not let this app read notifications');
  await open({ system: 'windows' });
  fireEvent.press(button(mirror));
  expect(
    await screen.findByText('Windows does not let this app read notifications'),
  ).toBeOnTheScreen();
  expect(button(mirror)).not.toBeChecked();
});

test('notifications can be switched off again', async () => {
  await open({ mirror: true });
  expect(button(mirror)).toBeChecked();
  fireEvent.press(button(mirror));
  await waitFor(() => expect(shell.calls.setMirror).toHaveBeenCalledWith(false));
});

test('a Mac cannot send its notifications, and says so', async () => {
  await open({ system: 'macos' });
  expect(screen.getByText('Not possible on a Mac')).toBeOnTheScreen();
  expect(button(mirror)).toBeDisabled();
  expect(button('Show notifications')).toBeEnabled();
});

const camera = 'Show the camera';

test('the camera is off until asked, and says what the system refuses', async () => {
  const refusal = 'macOS does not let tsynapse use the camera.';
  await open({ system: 'macos', cameraProblem: refusal });
  expect(button(camera)).not.toBeChecked();
  expect(screen.queryByText(refusal)).not.toBeOnTheScreen();
  fireEvent.press(button(camera));
  await waitFor(() => expect(shell.calls.setCamera).toHaveBeenCalledWith(true));
  await shell.show({ camera: true });
  expect(screen.getByText(refusal)).toBeOnTheScreen();
  await shell.show({ cameraProblem: null });
  expect(screen.queryByText(refusal)).not.toBeOnTheScreen();
});

test.each(['macos', 'windows'])(
  'beside an installed node the app of %s still gives the camera',
  async (system) => {
    const status = { state: 'elsewhere', holder: 'service', hub: 'http://hub.test' } as const;
    await open({ system, nodeReport: { status, missing: [] } });
    expect(button(camera)).toBeEnabled();
    expect(screen.queryByRole('switch', { name: 'Shell' })).toBeNull();
    expect(screen.queryByText('Not possible on a Mac')).toBeNull();
  },
);

test('no switch for notifications shows while the computer is not connected to a hub', async () => {
  await open({ node: false });
  expect(screen.queryByRole('switch', { name: mirror })).not.toBeOnTheScreen();
  expect(screen.queryByText('What other devices may do here')).toBeNull();
});

test('notifications that cannot be read are not offered', async () => {
  const status = {
    state: 'linked',
    device: 'hub',
    capabilities: ['battery', 'notifications'],
  } as const;
  await open({ mirror: true, nodeReport: { status, missing: [] } });
  expect(screen.getByText('Connected. Offers battery level, its notifications.')).toBeOnTheScreen();
  const reason = 'the session bus closed the connection';
  await shell.show({
    nodeReport: { status, missing: [{ capability: 'notifications', reason }] },
  });
  expect(screen.getByText('Connected. Offers battery level.')).toBeOnTheScreen();
  expect(screen.getByText(`Not available: its notifications. ${reason}`)).toBeOnTheScreen();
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
  fireEvent.press(button('Agents'));
  expect(await screen.findByText('choose a folder for agents first')).toBeOnTheScreen();
});

test('folders for agents are added and removed', async () => {
  await open({ agentFolders: ['/work/one'] });
  fireEvent.press(screen.getByText('Add a folder'));
  await shell.show({ agentFolders: ['/work/one', '/work/new'] });
  fireEvent.press(screen.getByRole('button', { name: 'Remove /work/one' }));
  await waitFor(() => expect(shell.calls.removeAgentFolder).toHaveBeenCalledWith('/work/one'));
  expect(shell.calls.addAgentFolder).toHaveBeenCalledTimes(1);
  expect(sure).not.toHaveBeenCalled();
});

test('a folder where agents may work is only removed after a yes', async () => {
  await open({ agent: true, agentFolders: ['/work/one'] });
  sure.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
  const remove = screen.getByRole('button', { name: 'Remove /work/one' });
  fireEvent.press(remove);
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(shell.calls.removeAgentFolder).not.toHaveBeenCalled();
  fireEvent.press(remove);
  await waitFor(() => expect(shell.calls.removeAgentFolder).toHaveBeenCalledWith('/work/one'));
});

test('files are received once a folder is chosen, and the folder can change', async () => {
  await open();
  expect(button('Receive files')).not.toBeChecked();
  expect(screen.queryByText('Another folder')).toBeNull();
  fireEvent.press(button('Receive files'));
  await waitFor(() => expect(shell.calls.setReceive).toHaveBeenCalledWith(true));
  await shell.show({ receiveFolder: '/work/received' });
  expect(button('Receive files')).toBeChecked();
  expect(screen.getByText('/work/received')).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Another folder'));
  await waitFor(() => expect(shell.calls.setReceive).toHaveBeenCalledTimes(2));
  expect(shell.calls.setReceive).toHaveBeenLastCalledWith(true);
  await waitFor(() => expect(button('Receive files')).not.toBeBusy());
  fireEvent.press(button('Receive files'));
  await waitFor(() => expect(shell.calls.setReceive).toHaveBeenLastCalledWith(false));
});

test('the folder for files opens, and what the system refuses is said', async () => {
  await open({ receiveFolder: '/work/received' });
  fireEvent.press(screen.getByText('Open the folder'));
  await waitFor(() => expect(shell.calls.openReceiveFolder).toHaveBeenCalledTimes(1));
  shell.refuse('openReceiveFolder', 'the folder for files is not there');
  const again = () => screen.getByRole('button', { name: 'Open the folder' });
  await waitFor(() => expect(again()).toBeEnabled());
  fireEvent.press(again());
  expect(await screen.findByText('the folder for files is not there')).toBeOnTheScreen();
});

test('receiving stays off when no folder is chosen', async () => {
  await open();
  shell.calls.setReceive.mockImplementation(() => Promise.resolve());
  fireEvent.press(button('Receive files'));
  await waitFor(() => expect(shell.calls.setReceive).toHaveBeenCalledWith(true));
  await waitFor(() => expect(button('Receive files')).not.toBeBusy());
  expect(button('Receive files')).not.toBeChecked();
});

const turnsOff = 'Sleep and shut down';

test('other devices may turn this computer off until its owner says no', async () => {
  await open();
  expect(button(turnsOff)).toBeChecked();
  fireEvent.press(button(turnsOff));
  await waitFor(() => expect(shell.calls.setPower).toHaveBeenCalledWith(false));
  await shell.show({ power: false });
  expect(button(turnsOff)).not.toBeChecked();
});

test('a desktop app that is older than the hub has no switch for turning it off', async () => {
  await open({ power: undefined });
  expect(screen.queryByRole('switch', { name: turnsOff })).toBeNull();
  expect(button('Shell')).toBeOnTheScreen();
});

test.each([
  ['Wake others', 'setWake', 'wake'],
  ['Control phones', 'setAdb', 'adb'],
] as const)('"%s" is on until the owner says no', async (name, call, right) => {
  await open();
  expect(button(name)).toBeChecked();
  fireEvent.press(button(name));
  await waitFor(() => expect(shell.calls[call]).toHaveBeenCalledWith(false));
  await shell.show({ [right]: false });
  expect(button(name)).not.toBeChecked();
  await shell.show({ [right]: undefined });
  expect(screen.queryByRole('switch', { name })).toBeNull();
  expect(button('Shell')).toBeOnTheScreen();
});

test('a computer stays awake while it works, until its owner says no', async () => {
  await open();
  const stayAwake = button('Awake while working');
  expect(stayAwake).toBeChecked();
  fireEvent.press(stayAwake);
  await waitFor(() => expect(shell.calls.setStayAwake).toHaveBeenCalledWith(false));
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
  expect(screen.queryByRole('switch', { name: 'Shell' })).toBeNull();
});

test('notifications say when they cannot reach the hub, and stay silent otherwise', async () => {
  const reason = 'reach the hub: connection refused';
  await open({ newsStatus: { state: 'unlinked', reason } });
  expect(screen.getByText(`Not connected, trying again. ${reason}`)).toBeOnTheScreen();
  await shell.show({ newsStatus: { state: 'linked', device: 'hub', capabilities: [] } });
  expect(screen.queryByText(/^(Not connected|Connected)/)).not.toBeOnTheScreen();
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

test('the node that was installed here has the link, so its switches are not shown', async () => {
  const status = { state: 'elsewhere', holder: 'service', hub: 'http://hub.test' } as const;
  await open({ system: 'linux', nodeReport: { status, missing: [] } });
  expect(
    screen.getByText(/connected by tsynapse from the install command, to http:\/\/hub.test/),
  ).toBeOnTheScreen();
  expect(screen.getByText(/Run it again with --capabilities/)).toBeOnTheScreen();
  expect(button('Connect to the hub')).toBeChecked();
  for (const name of ['Shell', 'Agents', mirror, camera]) {
    expect(screen.queryByRole('switch', { name })).toBeNull();
  }

  await shell.show({ system: 'linux', nodeReport: { status: { state: 'starting' }, missing: [] } });
  expect(button('Shell')).toBeOnTheScreen();
});

test('beside another tsynapse app nothing speaks of the install command', async () => {
  const status = { state: 'elsewhere', holder: 'app', hub: 'http://hub.test' } as const;
  await open({ system: 'linux', nodeReport: { status, missing: [] } });
  expect(
    screen.getByText(/connected by another tsynapse app, to http:\/\/hub.test/),
  ).toBeOnTheScreen();
  expect(screen.queryByText(/install command/)).not.toBeOnTheScreen();
});

test('Windows shows its notifications only to the app, so that switch stays beside an installed node', async () => {
  const status = { state: 'elsewhere', holder: 'service', hub: 'http://hub.test' } as const;
  const reason = 'Windows does not let this app read notifications';
  await open({
    system: 'windows',
    nodeReport: { status, missing: [{ capability: 'notifications', reason }] },
  });
  expect(screen.getByText(`Not available: its notifications. ${reason}`)).toBeOnTheScreen();
  expect(screen.getByText(/^The install command set up tsynapse here/)).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Shell' })).toBeNull();
  expect(button(mirror)).not.toBeChecked();
  fireEvent.press(button(mirror));
  await waitFor(() => expect(shell.calls.setMirror).toHaveBeenCalledWith(true));
});

test('the icon beside the heading tells more about what other devices may do', async () => {
  await open();
  fireEvent.press(screen.getByRole('button', { name: 'About What other devices may do here' }));
  expect(await screen.findByText(/^A shell runs with your rights/)).toBeOnTheScreen();
  expect(shell.calls.setTerminal).not.toHaveBeenCalled();
});

test('without the tray icon it says how the window comes back', async () => {
  await open();
  const hint = 'Open the app again to see the window';
  expect(button('Tray icon')).toBeChecked();
  expect(screen.queryByText(hint)).toBeNull();
  await shell.show({ tray: false });
  expect(screen.getByText(hint)).toBeOnTheScreen();
});
