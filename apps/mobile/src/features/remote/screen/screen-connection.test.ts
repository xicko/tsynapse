import { FakeSocket, lastSocket } from '@/testing/fake-socket';

import type { Quality } from './quality';
import { LostScreen, createScreenConnection } from './screen-connection';

const size = Uint8Array.from([0x80, 0, 0, 0, 0, 0, 2, 0x40, 0, 0, 5, 0]).buffer;
const picture = Uint8Array.from([0x20, 0, 0, 0, 0, 0, 3, 0xe8, 0, 0, 0, 1, 7]).buffer;
const realSocket = globalThis.WebSocket;

function createRig() {
  let count = 0;
  const open = jest.fn((_quality: Quality, _isDark: boolean) => {
    count += 1;
    const id = `s${count}`;
    return Promise.resolve({ id, addressOf: () => `ws://hub/screens/${id}/stream` });
  });
  const close = jest.fn();
  const onPacket = jest.fn();
  const mayPass = jest.fn(() => true);
  const connection = createScreenConnection({ open, close, onPacket, mayPass });
  return { connection, open, close, onPacket, mayPass };
}

const settle = () => jest.advanceTimersByTimeAsync(0);
const said = (socket: FakeSocket) =>
  socket.sent
    .filter((message) => typeof message === 'string')
    .map((text) => JSON.parse(text) as object);

async function showPicture() {
  await settle();
  const socket = lastSocket('/screens');
  socket.accept();
  socket.receive(size);
  socket.receive(picture);
  return socket;
}

beforeEach(() => {
  jest.useFakeTimers();
  FakeSocket.opened = [];
  globalThis.WebSocket = FakeSocket as unknown as typeof WebSocket;
});
afterEach(() => {
  jest.useRealTimers();
  globalThis.WebSocket = realSocket;
});

test('a screen is live with its first picture and says what has arrived', async () => {
  const { connection, open, onPacket } = createRig();
  connection.start();
  expect(connection.getState().kind).toBe('opening');
  connection.send(Uint8Array.of(1));
  const socket = await showPicture();
  expect(open).toHaveBeenCalledWith(
    { longestSide: 1280, bitRate: 3_000_000, framesPerSecond: 60 },
    false,
  );
  expect(connection.getState().kind).toBe('live');
  expect(onPacket).toHaveBeenCalledTimes(2);
  expect(socket.sent).toEqual([]);
  await jest.advanceTimersByTimeAsync(30);
  expect(said(socket)).toEqual([{ acknowledged: 25 }]);
  connection.send(Uint8Array.of(4, 0));
  expect(socket.sent.at(-1)).toEqual(Uint8Array.of(4, 0));
});

test('a lost socket joins the same screen at once, and a lost screen opens again', async () => {
  const { connection, open } = createRig();
  connection.start();
  (await showPicture()).drop();
  expect(connection.getState().kind).toBe('waiting');
  await settle();
  expect(FakeSocket.opened.map(({ url }) => url)).toEqual([
    'ws://hub/screens/s1/stream',
    'ws://hub/screens/s1/stream',
  ]);
  lastSocket('/screens').drop();
  await jest.advanceTimersByTimeAsync(1_000);
  expect(open).toHaveBeenCalledTimes(2);
  await showPicture();
  expect(connection.getState().kind).toBe('live');
});

test('the reason of the phone is kept while a new screen opens', async () => {
  const { connection, open, close } = createRig();
  connection.start();
  const socket = await showPicture();
  socket.receive(JSON.stringify({ problem: { detail: 'the phone stopped' } }));
  socket.end(4004);
  const { error } = connection.getState();
  expect(error).toBeInstanceOf(LostScreen);
  expect((error as LostScreen).problem).toEqual({ detail: 'the phone stopped' });
  expect(close).not.toHaveBeenCalled();
  await settle();
  expect(open).toHaveBeenCalledTimes(2);
});

test('a refusal ends the tries until somebody asks again', async () => {
  const { connection, open, mayPass } = createRig();
  const refusal = new Error('not allowed');
  open.mockRejectedValueOnce(refusal);
  mayPass.mockReturnValueOnce(false);
  connection.start();
  await jest.advanceTimersByTimeAsync(60_000);
  expect(mayPass).toHaveBeenCalledWith(refusal, false, 0);
  expect(connection.getState()).toEqual({ kind: 'failed', error: refusal });
  expect(open).toHaveBeenCalledTimes(1);
  connection.start();
  await showPicture();
  expect(connection.getState().kind).toBe('live');
});

test('a screen that opens after somebody left is closed', async () => {
  const { connection, close } = createRig();
  connection.start();
  connection.stop();
  await settle();
  expect(close).toHaveBeenCalledWith('s1');
  expect(FakeSocket.opened).toEqual([]);
  connection.resume();
  const socket = await showPicture();
  connection.stop();
  expect(close).toHaveBeenCalledWith('s2');
  expect(socket.closed).toBe(true);
  expect(connection.getState().kind).toBe('idle');
});

test('a socket that says nothing is joined again', async () => {
  const { connection } = createRig();
  connection.start();
  const socket = await showPicture();
  await jest.advanceTimersByTimeAsync(10_000);
  socket.receive(new ArrayBuffer(0));
  await jest.advanceTimersByTimeAsync(10_000);
  expect(connection.getState().kind).toBe('live');
  await jest.advanceTimersByTimeAsync(6_001);
  expect(FakeSocket.opened.length).toBe(2);
});

test('another window that takes the screen keeps it', async () => {
  const { connection, open } = createRig();
  connection.start();
  (await showPicture()).end(4001);
  await jest.advanceTimersByTimeAsync(60_000);
  expect(connection.getState().kind).toBe('taken');
  expect(open).toHaveBeenCalledTimes(1);
});

test('the quality follows the line and what was chosen', async () => {
  const { connection, open } = createRig();
  connection.start();
  const socket = await showPicture();
  connection.choose('low');
  expect(said(socket).at(-1)).toEqual({
    quality: { longestSide: 800, bitRate: 800_000, framesPerSecond: 24 },
  });
  connection.choose('automatic');
  socket.receive(JSON.stringify({ skipped: true }));
  await jest.advanceTimersByTimeAsync(1_000);
  expect(said(socket).at(-1)).toEqual({
    quality: { longestSide: 1024, bitRate: 1_500_000, framesPerSecond: 30 },
  });
  connection.darken(true);
  connection.askAgain();
  expect(said(socket).slice(-2)).toEqual([{ dark: true }, { again: true }]);
  socket.end(4004);
  await settle();
  expect(open).toHaveBeenLastCalledWith(expect.objectContaining({ longestSide: 1024 }), true);
});

test('a line that is too slow for the first picture gets a smaller one with each try', async () => {
  const { connection, open } = createRig();
  connection.start();
  for (let attempt = 0; attempt < 3; attempt += 1) {
    await settle();
    const socket = lastSocket('/screens');
    socket.accept();
    socket.receive(size);
    await jest.advanceTimersByTimeAsync(12_001);
    await jest.advanceTimersByTimeAsync(attempt * 2_500);
  }
  const sides = open.mock.calls.map(([{ longestSide }]) => longestSide);
  expect(sides).toEqual([1280, 800, 640, 640]);
});
