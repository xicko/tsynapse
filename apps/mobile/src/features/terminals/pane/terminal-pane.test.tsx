import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import * as Clipboard from 'expo-clipboard';
import { Linking } from 'react-native';

import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub, json } from '@/testing/fake-hub';
import { changeNetwork } from '@/testing/fake-network';
import { paintedText } from '@/testing/painted-text';
import { useThemeStore } from '@/theme/theme-store';

import { emulate, emulators, lastEmulator } from '../testing/fake-emulator';
import {
  answerTerminals,
  connectTo,
  createTerminal,
  openTerminalTab,
  streamOf,
  streamsOf,
  textSentTo,
} from '../testing/open-terminals';

jest.mock('../emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('../testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('expo-clipboard', () => ({
  getImageAsync: jest.fn(),
  getStringAsync: jest.fn(),
  hasImageAsync: jest.fn(() => Promise.resolve(false)),
  setStringAsync: jest.fn(),
}));

const appState = installFakeAppState();
const hub = installFakeHub();
const clipboard = jest.mocked(Clipboard);

const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));
const pressLater = async (name: string) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const agreeToPaste = async () => {
  const [, agree] = await screen.findAllByRole('button', { name: 'Paste' });
  fireEvent.press(agree ?? screen.getByText('Cancel'));
};
const pasted = () => lastEmulator().commands.filter((command) => command.do === 'paste');

beforeEach(async () => {
  clipboard.getStringAsync.mockReset();
  clipboard.setStringAsync.mockReset();
  answerTerminals(hub, [createTerminal('one')]);
  await openTerminalTab(hub, 'one');
});

describe('the key bar', () => {
  test('sends its keys to the program, and Ctrl changes the next letter', () => {
    press('Escape');
    press('Up arrow');
    press('Pipe');
    press('Control');
    expect(screen.getByRole('button', { name: /^Control, for the next key/ })).toBeOnTheScreen();
    emulate(({ onInput }) => onInput('c', true));
    expect(lastEmulator().commands.filter((command) => command.do !== 'begin')).toEqual([
      { do: 'press', key: 'escape', modifiers: { ctrl: false, alt: false, shift: false } },
      { do: 'press', key: 'up', modifiers: { ctrl: false, alt: false, shift: false } },
      { do: 'insert', text: '|' },
    ]);
    expect(textSentTo('one')).toEqual(['\x03']);
    expect(screen.getByRole('button', { name: 'Control' })).toBeOnTheScreen();
  });

  test('offers to copy only while something is selected', () => {
    expect(screen.queryByRole('button', { name: 'Copy' })).toBeNull();
    emulate(({ onSelection }) => onSelection(true));
    press('Copy');
    expect(lastEmulator().commands.at(-1)).toEqual({ do: 'copy' });
  });

  test.each(['dark', 'light'] as const)('can be read in the %s theme', (theme) => {
    act(() => useThemeStore.setState({ theme }));
    press('Control');
    const painted = paintedText(tamaguiConfig.themes[theme].background.val);
    const captions = painted.filter(({ text }) => ['Esc', 'Ctrl', '|', '~'].includes(text));
    expect(captions).toHaveLength(4);
    expect(captions.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
  });
});

describe('pasting', () => {
  test('one line goes straight to the program, without hidden control characters', async () => {
    clipboard.getStringAsync.mockResolvedValue('ls -l\x1b[201~\x03');
    press('Paste');
    await waitFor(() => expect(pasted()).toEqual([{ do: 'paste', text: 'ls -l[201~' }]));
  });

  test('several lines are shown first, and nothing is sent when that is refused', async () => {
    emulate(({ onPaste }) => onPaste('cd /srv\r\nmake\n'));
    expect(await screen.findByText('Paste 2 lines?')).toBeOnTheScreen();
    expect(screen.getByText(/cd \/srv\s+make/)).toBeOnTheScreen();
    press('Cancel');
    await waitFor(() => expect(screen.queryByText('Paste 2 lines?')).not.toBeOnTheScreen());
    expect(pasted()).toEqual([]);
  });

  test('several lines go out once that is agreed to', async () => {
    emulate(({ onPaste }) => onPaste('cd /srv\r\nmake\n'));
    await agreeToPaste();
    await waitFor(() => expect(pasted()).toEqual([{ do: 'paste', text: 'cd /srv\nmake\n' }]));
  });

  test('is given up when the connection was lost while the question was open', async () => {
    emulate(({ onPaste }) => onPaste('one\ntwo'));
    await screen.findByText('Paste 2 lines?');
    act(() => streamOf('one').drop());
    await agreeToPaste();
    expect(await screen.findByText('Not pasted')).toBeOnTheScreen();
    expect(pasted()).toEqual([]);
  });

  test('more than a terminal should take is refused', async () => {
    emulate(({ onPaste }) => onPaste('x'.repeat(512 * 1024 + 1)));
    expect(await screen.findByText('Too much to paste')).toBeOnTheScreen();
    expect(pasted()).toEqual([]);
  });

  test('a picture goes to the computer, and its path into the terminal', async () => {
    const arrived = jest.fn<undefined, [string, string | null, string]>();
    hub.respond('post', '/terminals/{terminalId}/pictures', ({ path, headers, bytes }) => {
      arrived(path, headers.get('content-type'), new TextDecoder().decode(bytes));
      return json(201, { text: "'/home/me too/picture-1.png'" });
    });
    clipboard.getStringAsync.mockResolvedValue('');
    clipboard.hasImageAsync.mockResolvedValueOnce(true);
    clipboard.getImageAsync.mockResolvedValueOnce({
      data: `data:image/png;base64,${btoa('pixels')}`,
      size: { width: 1, height: 1 },
    });
    press('Paste');
    await waitFor(() =>
      expect(pasted()).toEqual([{ do: 'paste', text: "'/home/me too/picture-1.png'" }]),
    );
    expect(arrived.mock.calls).toEqual([
      ['/terminals/one/pictures', 'application/octet-stream', 'pixels'],
    ]);
  });

  test('a picture that the computer cannot take leaves the terminal as it is', async () => {
    const detail = 'the tsyn on this computer is too old to take a picture. Update it';
    hub.fail('post', '/terminals/{terminalId}/pictures', 503, { detail });
    emulate(({ onPicture }) => onPicture(`data:image/png;base64,${btoa('pixels')}`));
    expect(await screen.findByText('Picture not pasted')).toBeOnTheScreen();
    expect(screen.getByText(/too old to take a picture/i)).toBeOnTheScreen();
    expect(pasted()).toEqual([]);
  });

  test('a picture that is too large is not sent', async () => {
    emulate(({ onPicture }) => onPicture(`data:image/png;base64,${'A'.repeat(14 * 1024 * 1024)}`));
    expect(await screen.findByText('The picture is too large')).toBeOnTheScreen();
    expect(hub.countOf('post', '/terminals/{terminalId}/pictures')).toBe(0);
  });

  test('says so when the clipboard is empty or closed to the app', async () => {
    clipboard.getStringAsync.mockResolvedValue('');
    press('Paste');
    expect(await screen.findByText('Nothing to paste')).toBeOnTheScreen();
    clipboard.getStringAsync.mockRejectedValue(new Error('denied'));
    press('Paste');
    expect(await screen.findByText('Could not paste')).toBeOnTheScreen();
  });
});

test.each([
  [true, 'Copied'],
  [false, 'Could not copy'],
])('a copy that the system answers with %s says %s', async (answer, message) => {
  clipboard.setStringAsync.mockResolvedValue(answer);
  emulate(({ onCopy }) => onCopy('some output'));
  expect(await screen.findByText(message)).toBeOnTheScreen();
  expect(clipboard.setStringAsync).toHaveBeenCalledWith('some output');
});

describe('a link in the output', () => {
  let openURL: jest.SpyInstance;
  beforeEach(() => {
    openURL = jest.spyOn(Linking, 'openURL').mockResolvedValue();
    openURL.mockClear();
  });

  test('opens only after its real target was shown', async () => {
    emulate(({ onLink }) => onLink('https://example.com@evil.test/login'));
    expect(await screen.findByText(/It opens evil\.test\./)).toBeOnTheScreen();
    expect(openURL).not.toHaveBeenCalled();
    press('Open');
    await waitFor(() =>
      expect(openURL).toHaveBeenCalledWith('https://example.com@evil.test/login'),
    );
  });

  test('can be copied instead', async () => {
    clipboard.setStringAsync.mockResolvedValue(true);
    emulate(({ onLink }) => onLink('https://example.test/a'));
    await screen.findByText('Open this link?');
    press('Copy the link');
    expect(await screen.findByText('Link copied')).toBeOnTheScreen();
    expect(clipboard.setStringAsync).toHaveBeenCalledWith('https://example.test/a');
    expect(openURL).not.toHaveBeenCalled();
  });

  test('stays closed when that is refused', async () => {
    emulate(({ onLink }) => onLink('https://example.test/'));
    await screen.findByText('Open this link?');
    press('Cancel');
    await waitFor(() => expect(screen.queryByText('Open this link?')).not.toBeOnTheScreen());
    expect(openURL).not.toHaveBeenCalled();
  });

  test('of another kind than the web does nothing', async () => {
    emulate(({ onLink }) => onLink('javascript:alert(1)'));
    emulate(({ onLink }) => onLink('tel:123'));
    await act(() => jest.advanceTimersByTimeAsync(500));
    expect(screen.queryByText('Open this link?')).toBeNull();
    expect(openURL).not.toHaveBeenCalled();
  });
});

describe('the connection', () => {
  test('that was lost says so, and can be tried at once', async () => {
    act(() => streamOf('one').drop());
    expect(await screen.findByText('Connection lost, trying again…')).toBeOnTheScreen();
    emulate(({ onInput }) => onInput('x', true));
    press('Try now');
    expect(streamsOf('one')).toHaveLength(2);
    connectTo('one');
    expect(textSentTo('one')).toEqual([]);
    expect(screen.queryByText(/Connect/)).toBeNull();
  });

  test('is made again when the app comes back', () => {
    appState.change('background');
    act(() => streamOf('one').drop());
    act(() => jest.advanceTimersByTime(120_000));
    expect(streamsOf('one')).toHaveLength(1);
    appState.change('active');
    expect(streamsOf('one')).toHaveLength(2);
  });

  test('is left alone by a short look at the notifications of iOS', () => {
    appState.change('inactive');
    appState.change('active');
    expect(streamsOf('one')).toHaveLength(1);
  });

  test('waits without a network, and is made again on the next one', async () => {
    changeNetwork('NONE');
    expect(await screen.findByText('This device is offline')).toBeOnTheScreen();
    changeNetwork('CELLULAR');
    connectTo('one');
    expect(screen.queryByText('This device is offline')).toBeNull();
    expect(streamsOf('one').length).toBeGreaterThan(1);
  });

  test('that another device took comes back only when asked', async () => {
    act(() => streamOf('one').end(4001));
    expect(await screen.findByText('Open somewhere else')).toBeOnTheScreen();
    act(() => jest.advanceTimersByTime(120_000));
    expect(streamsOf('one')).toHaveLength(1);
    press('Take it back');
    expect(streamsOf('one')).toHaveLength(2);
  });

  test('of the computer is named when it is the one that is lost', async () => {
    act(() => streamOf('one').receive('{"node":"away"}'));
    expect(await screen.findByText('desk is offline, the terminal waits for it')).toBeOnTheScreen();
    emulate(({ onInput }) => onInput('x', true));
    act(() => streamOf('one').receive('{"node":"linked"}'));
    expect(screen.queryByText(/is away/)).toBeNull();
    expect(textSentTo('one')).toEqual([]);
    expect(streamsOf('one')).toHaveLength(1);
  });

  test('that the hub does not understand asks for an update', async () => {
    act(() => streamOf('one').end(1008));
    expect(await screen.findByText('The hub did not accept this app')).toBeOnTheScreen();
  });
});

test('output that nobody saw and that is gone is told', async () => {
  const replay = { bytes: 0, complete: false, modes: '', skipped: 5_000_000 };
  act(() => streamOf('one').receive(JSON.stringify({ replay })));
  expect(await screen.findByText('Only the newest output is here')).toBeOnTheScreen();
  expect(screen.getByText(/^4\.8 MB that came before it/)).toBeOnTheScreen();
});

describe('the end', () => {
  test('of the shell shows its code, and a new one can be opened there', async () => {
    act(() => streamOf('one').receive('{"exitCode":130}'));
    expect(await screen.findByText('The shell ended with code 130')).toBeOnTheScreen();
    expect(screen.queryByRole('toolbar', { name: 'Terminal keys' })).toBeNull();
    hub.answer('post', '/terminals', createTerminal('next'));
    press('Open a new one');
    await waitFor(() => expect(streamsOf('next')).toHaveLength(1));
    expect(emulators()).toHaveLength(1);
  });

  test('of a terminal the hub lost leads back to the list', async () => {
    act(() => streamOf('one').end(4004));
    expect(await screen.findByText('This terminal no longer exists')).toBeOnTheScreen();
    hub.answer('get', '/terminals', { items: [] });
    await pressLater('Leave');
    expect(await screen.findByText('Open a new one on')).toBeOnTheScreen();
    expect(emulators()).toHaveLength(0);
  });
});
