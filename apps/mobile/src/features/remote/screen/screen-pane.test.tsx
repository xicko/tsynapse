import type { Screen } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';
import { openApp } from '@/testing/open-app';
import { answerAsConnected, phone, pressTab, rememberPhone } from '@/testing/open-shell-tab';

import { useRemoteStore } from '../remote-store';

import { lastPlayer, play } from './testing/fake-player';

jest.mock('./player/player-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakePlayerView: unknown }>('./testing/fake-player').FakePlayerView,
}));

const size = Uint8Array.from([0x80, 0, 0, 0, 0, 0, 2, 0x40, 0, 0, 5, 0]).buffer;
const picture = Uint8Array.from([0x20, 0, 0, 0, 0, 0, 3, 0xe8, 0, 0, 0, 1, 7]).buffer;

const appState = installFakeAppState();
const hub = installFakeHub();
const opened: Screen = {
  id: 'view',
  deviceId: phone.id,
  nodeId: 'desk',
  createdAt: '2026-01-02T03:04:05Z',
};
const sockets = () => FakeSocket.opened.filter(({ url }) => url.includes('/screens/'));
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

beforeEach(() => {
  answerAsConnected(hub, [phone]);
  hub.respond('post', '/screens', () => json(201, opened));
  hub.respond('delete', '/screens/{screenId}', () => json(204, undefined));
});
afterEach(() => act(() => useRemoteStore.setState({ screenRequest: null, quality: 'automatic' })));

async function openScreenTab() {
  rememberPhone(hub, phone.id);
  const app = await openApp(hub, '/shell');
  await screen.findByRole('tab', { name: 'Screen' });
  pressTab('Screen');
  return app;
}

async function showPicture() {
  await waitFor(() => expect(sockets()).not.toHaveLength(0));
  const socket = lastSocket('/screens/view/stream');
  act(() => {
    socket.accept();
    socket.receive(size);
    socket.receive(picture);
  });
  play(({ onShown }) => onShown());
  return socket;
}

const menu = async () => within(await screen.findByTestId('menu-sheet'));

test('one press shows the screen, and its buttons reach the phone', async () => {
  await openScreenTab();
  expect(await screen.findByText(`Connecting to ${phone.displayName}…`)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Recent apps' })).toBeDisabled();
  const socket = await showPicture();
  expect(screen.queryByText(/^Connecting/)).toBeNull();
  expect(lastPlayer().commands).toHaveLength(2);
  press('Home');
  expect(socket.sent.filter((sent) => sent instanceof Uint8Array)).toHaveLength(2);
  play(({ onMessage }) => onMessage('BAA='));
  expect(socket.sent.at(-1)).toEqual(Uint8Array.of(4, 0));
});

test('an address or the last part never starts a view by itself', async () => {
  rememberPhone(hub, phone.id);
  await openApp(hub, '/shell?section=screen');
  expect(await screen.findByText(/The phone does not show that somebody looks/)).toBeOnTheScreen();
  expect(sockets()).toEqual([]);
  press('Show the screen');
  await showPicture();
});

test('the quality and the display are changed from the menus, and stop ends the view', async () => {
  await openScreenTab();
  const socket = await showPicture();
  press('Quality');
  fireEvent.press((await menu()).getByText(/^Low,/));
  await waitFor(() => expect(useRemoteStore.getState().quality).toBe('low'));
  await waitFor(() => expect(socket.sent.at(-1)).toContain('"framesPerSecond":24'));
  press('More');
  fireEvent.press((await menu()).getByText('Phone display off'));
  await waitFor(() => expect(socket.sent.at(-1)).toBe('{"dark":true}'));
  press('More');
  fireEvent.press((await menu()).getByText('Stop'));
  expect(await screen.findByRole('button', { name: 'Show the screen' })).toBeOnTheScreen();
  expect(socket.closed).toBe(true);
  await waitFor(() => expect(hub.countOf('delete', '/screens/{screenId}')).toBe(1));
});

test('a phone that cannot be reached says why, and can be tried again', async () => {
  hub.respond('post', '/screens', () =>
    problem(502, { type: 'urn:tsynapse:adb:refused', detail: 'the port is closed' }),
  );
  await openScreenTab();
  expect(await screen.findByText(/port is closed/i)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'How to open it' })).toBeOnTheScreen();
  expect(sockets()).toEqual([]);
});

test('a lost connection goes on by itself, and one that was taken only on request', async () => {
  await openScreenTab();
  const socket = await showPicture();
  act(() => socket.drop());
  expect(await screen.findByText('Connection lost, trying again…')).toBeOnTheScreen();
  await waitFor(() => expect(sockets()).toHaveLength(2));
  const next = await showPicture();
  expect(screen.queryByText('Connection lost, trying again…')).toBeNull();
  act(() => next.end(4001));
  expect(await screen.findByText('Open somewhere else')).toBeOnTheScreen();
  press('Take it back');
  await showPicture();
});

test('an app in the background lets go of the phone and takes it again', async () => {
  await openScreenTab();
  const socket = await showPicture();
  appState.change('background');
  expect(socket.closed).toBe(true);
  appState.change('active');
  await waitFor(() => expect(sockets()).toHaveLength(2));
  await showPicture();
});

test('a view ends with the tab', async () => {
  await openScreenTab();
  const socket = await showPicture();
  pressTab('Actions');
  await waitFor(() => expect(socket.closed).toBe(true));
});
