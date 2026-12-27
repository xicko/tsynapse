import type { AdbResult, Terminal } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { storage, storageKeys } from '@/storage/storage';
import { installFakeHub } from '@/testing/fake-hub';
import { openTab } from '@/testing/open-tab';
import {
  answerAsConnected,
  openShellAgain,
  openShellTab,
  phone,
  tablet,
} from '@/testing/open-shell-tab';

import { useRemoteStore } from './remote-store';

jest.mock('@/features/terminals/emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>(
    '@/features/terminals/testing/fake-emulator',
  ).FakeEmulatorView,
}));

const hub = installFakeHub();
const commandsPath = '/devices/{deviceId}/adb/commands';
const result: AdbResult = { nodeId: 'desk', exitCode: 0, output: 'done\n', truncated: false };
const live: Terminal = {
  id: 'live-1',
  nodeId: 'desk',
  deviceId: phone.id,
  createdAt: '2026-01-02T03:04:05Z',
  running: 'logcat',
};

const field = () => screen.getByLabelText('ADB command');
const bodies = (end: string) =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path.endsWith(end))
    .map(({ body }) => body);
const commands = () => bodies('/adb/commands');
const terminals = () => bodies('/terminals');
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const pressKey = (key: string) =>
  fireEvent(field(), 'keyPress', { nativeEvent: { key }, preventDefault: () => undefined });

function run(text: string) {
  fireEvent.changeText(field(), text);
  press('Send command');
}

function remember(...ran: readonly (readonly [string, string])[]) {
  act(() => {
    for (const [text, deviceId] of ran) useRemoteStore.getState().rememberCommand(text, deviceId);
  });
}

beforeEach(() => {
  answerAsConnected(hub);
  hub.answer('post', commandsPath, result);
});

afterEach(() => jest.restoreAllMocks());

describe('an empty terminal', () => {
  test('offers useful commands, which only fill the field', async () => {
    await openShellTab(hub, 'Terminal');
    const names = ['Model and Android version', 'Battery', 'Storage', 'Running apps', 'Restart'];
    for (const name of names) {
      expect(screen.getByRole('button', { name: new RegExp(`^${name}: `) })).toBeOnTheScreen();
    }
    press(/^Last 200 lines of the log: /);
    expect(field().props.value).toBe('logcat -t 200');
    await act(() => jest.advanceTimersByTimeAsync(1_000));
    expect(commands()).toEqual([]);
    press('Send command');
    await waitFor(() => expect(commands()).toEqual([{ arguments: ['logcat', '-t', '200'] }]));
  });
});

describe('commands that were used before', () => {
  test('of this phone are offered, and those that match while typing', async () => {
    await openShellTab(hub, 'Terminal');
    remember(['shell df -h', tablet.id], ['shell uptime', phone.id]);
    expect(screen.getByRole('button', { name: 'shell uptime' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'shell df -h' })).toBeNull();
    fireEvent.changeText(field(), 'df');
    expect(screen.queryByRole('button', { name: 'shell uptime' })).toBeNull();
    press('shell df -h');
    expect(field().props.value).toBe('shell df -h');
    expect(commands()).toEqual([]);
  });

  test('are kept on this device, but none with a typed secret', async () => {
    await openShellTab(hub, 'Terminal');
    run('shell id');
    run('shell input text 4711');
    await waitFor(() => expect(commands()).toHaveLength(2));
    const saved = storage.getString(storageKeys.remoteMemory);
    expect(saved).toContain('shell id');
    expect(saved).not.toContain('4711');
  });

  test('can be taken from the whole list, removed one by one or all at once', async () => {
    await openShellTab(hub, 'Terminal');
    remember(['shell a', phone.id], ['shell b', tablet.id], ['shell c', phone.id]);
    const openList = async () => {
      press('Recent commands');
      return within(await screen.findByTestId('command-history-sheet'));
    };
    const list = await openList();
    fireEvent.press(list.getByRole('button', { name: 'Forget shell a' }));
    expect(list.queryByRole('button', { name: 'shell a' })).toBeNull();
    fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
    expect(await list.findByRole('button', { name: 'shell a' })).toBeOnTheScreen();
    fireEvent.press(list.getByRole('button', { name: 'Forget shell a' }));
    fireEvent.press(list.getByRole('button', { name: 'shell b' }));
    await waitFor(() => expect(field().props.value).toBe('shell b'));
    await waitFor(() =>
      expect(screen.queryByTestId('command-history-sheet')).not.toBeOnTheScreen(),
    );

    fireEvent.press((await openList()).getByRole('button', { name: 'Clear history' }));
    await waitFor(() =>
      expect(screen.queryByTestId('command-history-sheet')).not.toBeOnTheScreen(),
    );
    expect(screen.queryByRole('button', { name: 'Recent commands' })).toBeNull();
    expect(storage.getString(storageKeys.remoteMemory)).not.toContain('shell');
    fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
    expect(await screen.findByRole('button', { name: 'Recent commands' })).toBeOnTheScreen();
    expect(storage.getString(storageKeys.remoteMemory)).toContain('shell c');
  });

  test('give a half written command back, and say nothing when none is lost', async () => {
    await openShellTab(hub, 'Terminal');
    remember(['shell uptime', phone.id], ['shell df -h', phone.id]);
    const replaced = () => screen.queryByText('Your command was replaced');
    fireEvent.changeText(field(), 'shell d');
    press('shell df -h');
    press('Recent commands');
    const list = within(await screen.findByTestId('command-history-sheet'));
    fireEvent.press(list.getByRole('button', { name: 'shell uptime' }));
    await waitFor(() => expect(field().props.value).toBe('shell uptime'));
    expect(replaced()).toBeNull();
    fireEvent.changeText(field(), 'shell dumpsys activity | grep');
    press('Recent commands');
    fireEvent.press(
      within(await screen.findByTestId('command-history-sheet')).getByRole('button', {
        name: 'shell uptime',
      }),
    );
    expect(await screen.findByText('Your command was replaced')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Undo' }));
    expect(field().props.value).toBe('shell dumpsys activity | grep');
  });

  test('come back with the arrow keys on a computer, and the typed text after them', async () => {
    await openShellTab(hub, 'Terminal');
    remember(['shell one', phone.id], ['shell two', phone.id], ['shell other', tablet.id]);
    jest.replaceProperty(Platform, 'OS', 'web');
    fireEvent.changeText(field(), 'dev');
    const shown = (key: string) => {
      pressKey(key);
      return field().props.value as string;
    };
    expect(shown('ArrowUp')).toBe('shell two');
    expect(shown('ArrowUp')).toBe('shell one');
    expect(shown('ArrowUp')).toBe('shell one');
    expect(shown('ArrowDown')).toBe('shell two');
    expect(shown('ArrowDown')).toBe('dev');
    expect(shown('ArrowDown')).toBe('dev');
  });
});

describe('a command that restarts the phone', () => {
  test('is only sent after a yes, and stays in the field after a no', async () => {
    await openShellTab(hub, 'Terminal');
    run('reboot');
    expect(await screen.findByText('Restart or turn off phone?')).toBeOnTheScreen();
    press('Cancel');
    await waitFor(() => expect(screen.queryByTestId('confirm-sheet')).not.toBeOnTheScreen());
    expect(field().props.value).toBe('reboot');
    expect(commands()).toEqual([]);
    press('Send command');
    await screen.findByText('Restart or turn off phone?');
    press('Send it');
    await waitFor(() => expect(commands()).toEqual([{ arguments: ['reboot'] }]));
    expect(field().props.value).toBe('');
  });

  test('is only sent again after another yes', async () => {
    hub.fail('post', commandsPath, 503, { type: 'urn:tsynapse:adb:not-ready', detail: 'not yet' });
    await openShellTab(hub, 'Terminal');
    run('reboot');
    await screen.findByText('Restart or turn off phone?');
    press('Send it');
    await screen.findByText('Not yet.');
    press('Try again');
    expect(await screen.findByText('Restart or turn off phone?')).toBeOnTheScreen();
    expect(commands()).toHaveLength(1);
    press('Send it');
    await waitFor(() => expect(commands()).toHaveLength(2));
  });
});

describe('a command that does not end', () => {
  const openTerminal = () => {
    hub.answer('post', '/terminals', () => {
      hub.answer('get', '/terminals', { items: [live] });
      return live;
    });
  };

  test('shows what it printed, and that its time was over', async () => {
    hub.answer('post', commandsPath, { ...result, output: 'line', timedOut: true, exitCode: -1 });
    openTerminal();
    const app = await openShellTab(hub, 'Terminal');
    run('shell sleep 60');
    expect(await screen.findByText('line')).toBeOnTheScreen();
    expect(screen.getByText('Stopped after 30 seconds')).toBeOnTheScreen();
    expect(screen.queryByText(/Exit code/)).toBeNull();
    press('Run live');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=live-1'));
    expect(terminals()).toEqual([
      expect.objectContaining({ deviceId: phone.id, arguments: ['shell', 'sleep', '60'] }),
    ]);
  });

  test('opens as a live view at once, and the page leads back to it', async () => {
    openTerminal();
    const app = await openShellTab(hub, 'Terminal');
    run('logcat');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=live-1'));
    expect(terminals()).toEqual([
      expect.objectContaining({ deviceId: phone.id, arguments: ['logcat'] }),
    ]);
    expect(commands()).toEqual([]);
    openTab('Devices');
    await openShellAgain();
    fireEvent.press(await screen.findByRole('button', { name: /^Live: logcat, since/ }));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=live-1'));
  });

  test('opens the shell of the phone without arguments', async () => {
    openTerminal();
    await openShellTab(hub, 'Terminal');
    press('Shell of the phone');
    await waitFor(() => expect(terminals()).toHaveLength(1));
    expect(terminals()[0]).not.toHaveProperty('arguments');
    expect(terminals()[0]).not.toHaveProperty('nodeId');
  });

  test('is sent the old way when the computer runs an older version', async () => {
    const type = 'urn:tsynapse:adb:older-node';
    hub.fail('post', '/terminals', 503, { type, detail: 'desk runs an older version' });
    await openShellTab(hub, 'Terminal');
    run('logcat');
    await waitFor(() => expect(commands()).toEqual([{ arguments: ['logcat'] }]));
  });
});
