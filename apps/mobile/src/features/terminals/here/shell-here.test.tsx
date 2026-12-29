import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { changeTailnet, phone, resetPhone } from '@/testing/fake-phone';
import { createFakeShells } from '@/testing/fake-shells';
import { FakeSocket } from '@/testing/fake-socket';

import { useTerminalStore } from '../terminal-store';
import { emulate, lastEmulator } from '../testing/fake-emulator';
import { answerTerminals, createTerminal, openTerminalTab } from '../testing/open-terminals';
import { usesTouch } from '../uses-touch';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('../emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('../testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('../uses-touch');

const hub = installFakeHub();
const opens = 'Open a terminal on This phone';
let shells: ReturnType<typeof createFakeShells>;

const streams = () => FakeSocket.opened.filter(({ url }) => url.includes('/stream'));
const written = () =>
  lastEmulator().commands.flatMap((command) =>
    command.do === 'write' ? [atob(command.base64)] : [],
  );

async function openOne() {
  const app = await openTerminalTab(hub);
  fireEvent.press(await screen.findByRole('button', { name: opens }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=here-1'));
  await waitFor(() => expect(written()).toEqual(['$ ']));
  return app;
}

beforeEach(() => {
  jest.mocked(usesTouch).mockReturnValue(true);
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  resetPhone();
  shells = createFakeShells();
  phone.shells = shells.native;
  answerTerminals(hub);
});

test('a shell of the phone needs neither a computer nor the hub', async () => {
  await openOne();
  expect(shells.sizes.at(-1)).toBe('40x20');
  act(() => shells.print('here-1', 'hello'));
  expect(written()).toEqual(['$ ', 'hello']);
  emulate(({ onInput, onWritten }) => {
    onInput('ls\r', false);
    onWritten(1, 7);
  });
  expect(shells.typed).toEqual(['ls\r']);
  expect(shells.acknowledged()).toBe(7);
  expect(hub.requests.filter(({ method }) => method === 'POST')).toEqual([]);
  expect(streams()).toEqual([]);
});

test('is offered while the hub does not answer', async () => {
  hub.fail('get', '/terminals', 500);
  hub.fail('get', '/nodes', 500);
  await openOne();
});

test('is offered at once without a tailnet, and stays while the hub is looked for again', async () => {
  phone.tailnet = 'off';
  hub.silentAddresses.add(hub.url);
  await openOne();
  act(() => changeTailnet('ok'));
  expect(screen.getByLabelText('Terminal on This phone')).toBeOnTheScreen();
  act(() => shells.print('here-1', 'hello'));
  expect(written()).toEqual(['$ ', 'hello']);
});

test('stands in the sheet while the hub is looked for', async () => {
  phone.tailnet = 'off';
  hub.silentAddresses.add(hub.url);
  await openOne();
  act(() => changeTailnet('ok'));
  fireEvent.press(screen.getByRole('button', { name: 'Terminal: This phone' }));
  expect(await screen.findByText('Looking for your computers…')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: /^This phone, since/ })).toBeOnTheScreen();
});

test('opening and closing do not wait for a hub that is away', async () => {
  phone.tailnet = 'off';
  hub.silentAddresses.add(hub.url);
  await shells.native.open('app', 80, 24);
  await openTerminalTab(hub);
  fireEvent.press(await screen.findByRole('button', { name: /^Close the terminal on This phone/ }));
  fireEvent.press(await screen.findByRole('button', { name: 'Close terminal' }));
  await waitFor(() => expect(shells.native.list()).toEqual([]));

  jest.spyOn(shells.native, 'open').mockRejectedValueOnce(new Error('no'));
  fireEvent.press(await screen.findByRole('button', { name: opens }));
  expect(await screen.findByText('Could not open a shell on this phone')).toBeOnTheScreen();
  expect(screen.getByText('Try again.')).toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: opens })).toBeEnabled());
});

test('stands in the list with the others and is closed there', async () => {
  answerTerminals(hub, [createTerminal('far')]);
  await shells.native.open('app', 80, 24);
  await openTerminalTab(hub);
  expect(await screen.findAllByRole('button', { name: /^(?!Close).*since/ })).toHaveLength(2);
  fireEvent.press(screen.getByRole('button', { name: /^Close the terminal on This phone/ }));
  expect(await screen.findByText('Programs that still run in it are ended.')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Close terminal' }));
  await waitFor(() => expect(shells.native.list()).toEqual([]));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /^This phone, since/ })).not.toBeOnTheScreen(),
  );
  expect(hub.requests.filter(({ method }) => method === 'DELETE')).toEqual([]);
});

test('says how it ended and opens a new one', async () => {
  const app = await openOne();
  act(() => shells.end('here-1', 3));
  expect(await screen.findByText('The shell ended with code 3')).toBeOnTheScreen();
  await act(() => shells.native.open('app', 80, 24));
  fireEvent.press(screen.getByRole('button', { name: 'Open a new one' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=here-2'));
});

test('is not offered where the app opens no shell', async () => {
  phone.shells = null;
  await openTerminalTab(hub);
  expect(await screen.findByRole('button', { name: 'Open a terminal on laptop' })).toBeVisible();
  expect(screen.queryByRole('button', { name: opens })).toBeNull();
});

describe('with root', () => {
  const opensWithRoot = 'Open with root on this phone';
  const question = 'Open a shell with root?';
  const agree = () => fireEvent.press(screen.getByRole('button', { name: 'Open with root' }));

  test('asks before each one', async () => {
    shells.root();
    const app = await openTerminalTab(hub);
    fireEvent.press(await screen.findByRole('button', { name: opensWithRoot }));
    expect(await screen.findByText(question)).toBeOnTheScreen();
    expect(shells.native.list()).toEqual([]);
    agree();
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=here-1'));
    await waitFor(() => expect(written()).toEqual(['# ']));
    expect(shells.native.list()).toMatchObject([{ here: 'root' }]);

    act(() => shells.end('here-1', 13));
    expect(await screen.findByText(/^When your root app refused it/)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Open a new one' }));
    expect(await screen.findByText(question)).toBeOnTheScreen();
    expect(shells.native.list()).toEqual([]);
  });

  test('opens nothing after a no', async () => {
    shells.root();
    await openTerminalTab(hub);
    fireEvent.press(await screen.findByRole('button', { name: opensWithRoot }));
    await screen.findByText(question);
    fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    expect(shells.native.list()).toEqual([]);
  });

  test('is not offered without it', async () => {
    await openTerminalTab(hub);
    expect(await screen.findByRole('button', { name: opens })).toBeVisible();
    expect(screen.queryByRole('button', { name: opensWithRoot })).toBeNull();
  });
});
