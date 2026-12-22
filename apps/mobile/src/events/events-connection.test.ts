import { FakeSocket, lastSocket } from '@/testing/fake-socket';

import { createEventsConnection } from './events-connection';

const url = 'ws://hub.test:7420/api/v1/events';
const original = globalThis.WebSocket;
const handlers = { onEvent: jest.fn(), onReady: jest.fn() };

const connect = () => createEventsConnection(url, handlers);
const socketAt = (index: number) => {
  const socket = FakeSocket.opened[index];
  if (!socket) throw new Error(`Socket ${index} was not opened`);
  return socket;
};

beforeEach(() => {
  jest.useFakeTimers();
  jest.resetAllMocks();
  jest.spyOn(Math, 'random').mockReturnValue(1);
  FakeSocket.opened = [];
  Object.assign(globalThis, { WebSocket: FakeSocket });
});
afterEach(() => {
  jest.restoreAllMocks();
  jest.useRealTimers();
  Object.assign(globalThis, { WebSocket: original });
});

test('it is open only after ready, and the first ready is not a resume', () => {
  const connection = connect();
  connection.start();
  expect(lastSocket().url).toBe(url);
  expect(connection.getStatus()).toBe('connecting');
  lastSocket().receiveEvent('ready');
  expect(connection.getStatus()).toBe('open');
  expect(handlers.onReady).toHaveBeenCalledWith({ resumed: false });
});

test('ready after a lost connection is a resume', () => {
  const connection = connect();
  connection.start();
  lastSocket().receiveEvent('ready');
  lastSocket().drop();
  expect(connection.getStatus()).toBe('waiting');
  jest.advanceTimersByTime(1_000);
  lastSocket().receiveEvent('ready');
  expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: true });
});

test('ready after a failed first attempt is a resume, since events were missed', () => {
  const connection = connect();
  connection.start();
  lastSocket().drop();
  jest.advanceTimersByTime(1_000);
  lastSocket().receiveEvent('ready');
  expect(handlers.onReady).toHaveBeenCalledWith({ resumed: true });
});

test('waits longer after each failure, up to half a minute, and starts over once open', () => {
  const connection = connect();
  connection.start();
  for (const delay of [1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000]) {
    const before = FakeSocket.opened.length;
    lastSocket().drop();
    jest.advanceTimersByTime(delay - 1);
    expect(FakeSocket.opened).toHaveLength(before);
    jest.advanceTimersByTime(1);
    expect(FakeSocket.opened).toHaveLength(before + 1);
  }
  lastSocket().receiveEvent('ready');
  const before = FakeSocket.opened.length;
  lastSocket().drop();
  jest.advanceTimersByTime(1_000);
  expect(FakeSocket.opened).toHaveLength(before + 1);
});

test('a socket that never says ready is replaced', () => {
  const connection = connect();
  connection.start();
  jest.advanceTimersByTime(10_000);
  expect(socketAt(0).closed).toBe(true);
  expect(connection.getStatus()).toBe('waiting');
  jest.advanceTimersByTime(1_000);
  expect(FakeSocket.opened).toHaveLength(2);
});

test('an open socket is not cut off by the ready timeout', () => {
  const connection = connect();
  connection.start();
  lastSocket().receiveEvent('ready');
  jest.advanceTimersByTime(60_000);
  expect(connection.getStatus()).toBe('open');
});

test('a socket that cannot be made is tried again', () => {
  const connection = connect();
  Object.assign(globalThis, {
    WebSocket: () => {
      throw new SyntaxError('bad url');
    },
  });
  connection.start();
  expect(connection.getStatus()).toBe('waiting');
  Object.assign(globalThis, { WebSocket: FakeSocket });
  jest.advanceTimersByTime(1_000);
  expect(connection.getStatus()).toBe('connecting');
});

test('events and closes from a replaced socket are ignored', () => {
  const connection = connect();
  connection.start();
  const first = lastSocket();
  connection.reconnect();
  first.receiveEvent('ready');
  first.receiveEvent('devices.synced');
  expect(connection.getStatus()).toBe('connecting');
  expect(handlers.onEvent).not.toHaveBeenCalled();
  lastSocket().receiveEvent('ready');
  first.drop();
  expect(connection.getStatus()).toBe('open');
  expect(FakeSocket.opened).toHaveLength(2);
});

test('stopping while connecting or waiting leaves nothing running', () => {
  const connection = connect();
  connection.start();
  connection.stop();
  expect(lastSocket().closed).toBe(true);
  lastSocket().receiveEvent('ready');
  expect(connection.getStatus()).toBe('stopped');
  connection.start();
  lastSocket().drop();
  connection.stop();
  expect(jest.getTimerCount()).toBe(0);
  connection.retryNow();
  connection.reconnect();
  expect(FakeSocket.opened).toHaveLength(2);
});

test('starting twice opens one socket', () => {
  const connection = connect();
  connection.start();
  connection.start();
  expect(FakeSocket.opened).toHaveLength(1);
});

test('retrying now skips the wait but leaves a live socket alone', () => {
  const connection = connect();
  connection.start();
  lastSocket().drop();
  connection.retryNow();
  expect(FakeSocket.opened).toHaveLength(2);
  lastSocket().receiveEvent('ready');
  connection.retryNow();
  jest.advanceTimersByTime(60_000);
  expect(FakeSocket.opened).toHaveLength(2);
});

test('messages it does not understand are ignored', () => {
  const connection = connect();
  connection.start();
  const socket = lastSocket();
  socket.receiveEvent('ready');
  for (const message of ['', 'null', '{', '{"type":"future.event"}', '{"type":1}', new Blob()]) {
    socket.receive(message);
  }
  expect(handlers.onEvent).not.toHaveBeenCalled();
  socket.receiveEvent('devices.synced');
  expect(handlers.onEvent).toHaveBeenCalledTimes(1);
  expect(connection.getStatus()).toBe('open');
});

test('subscribers hear each change once and none after leaving', () => {
  const connection = connect();
  const heard = jest.fn();
  const leave = connection.subscribe(heard);
  connection.start();
  lastSocket().receiveEvent('ready');
  lastSocket().receiveEvent('ready');
  expect(heard).toHaveBeenCalledTimes(2);
  leave();
  connection.stop();
  expect(heard).toHaveBeenCalledTimes(2);
});
