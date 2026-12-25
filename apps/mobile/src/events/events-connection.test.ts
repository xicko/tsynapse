import { FakeSocket, lastSocket } from '@/testing/fake-socket';

import { createEventsConnection } from './events-connection';

const url = 'ws://hub.test:7420/api/v1/events';
const original = globalThis.WebSocket;
const handlers = { onEvent: jest.fn(), onReady: jest.fn() };

const connect = () => createEventsConnection(() => url, handlers);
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
  lastSocket().receiveEvent('ready', { release: '1.2.3' });
  expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: true, release: '1.2.3' });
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
  jest.advanceTimersByTime(59_000);
  expect(connection.getStatus()).toBe('open');
  expect(FakeSocket.opened).toHaveLength(1);
});

test('a socket that was quiet for a minute is replaced without looking lost', () => {
  const connection = connect();
  const heard = jest.fn();
  connection.start();
  lastSocket().receiveEvent('ready');
  connection.subscribe(heard);
  jest.advanceTimersByTime(59_000);
  lastSocket().receive('{"type":"future.event"}');
  jest.advanceTimersByTime(59_000);
  expect(FakeSocket.opened).toHaveLength(1);
  jest.advanceTimersByTime(1_000);
  expect(FakeSocket.opened).toHaveLength(2);
  expect(socketAt(0).closed).toBe(true);
  lastSocket().receiveEvent('ready');
  expect(heard).not.toHaveBeenCalled();
  expect(connection.getStatus()).toBe('open');
  expect(handlers.onReady).toHaveBeenCalledTimes(2);
  expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: false });
  jest.advanceTimersByTime(60_000);
  expect(FakeSocket.opened).toHaveLength(3);
});

test('a quiet socket that cannot be replaced is lost', () => {
  const connection = connect();
  connection.start();
  lastSocket().receiveEvent('ready');
  jest.advanceTimersByTime(60_000);
  expect(connection.getStatus()).toBe('open');
  jest.advanceTimersByTime(10_000);
  expect(connection.getStatus()).toBe('waiting');
  jest.advanceTimersByTime(1_000);
  lastSocket().receiveEvent('ready');
  expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: true });
  jest.advanceTimersByTime(60_000);
  lastSocket().receiveEvent('ready');
  expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: false });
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
  connection.checkNow();
  connection.interrupt();
  connection.reconnect();
  expect(connection.getStatus()).toBe('stopped');
  expect(jest.getTimerCount()).toBe(0);
  expect(FakeSocket.opened).toHaveLength(2);
});

test('starting twice opens one socket', () => {
  const connection = connect();
  connection.start();
  connection.start();
  expect(FakeSocket.opened).toHaveLength(1);
});

test('checking now skips the wait but leaves a socket alone that was heard from', () => {
  const connection = connect();
  connection.start();
  lastSocket().drop();
  connection.checkNow();
  expect(FakeSocket.opened).toHaveLength(2);
  lastSocket().receiveEvent('ready');
  jest.advanceTimersByTime(50_000);
  connection.checkNow();
  expect(FakeSocket.opened).toHaveLength(2);
});

test('checking now replaces a socket that was quiet while the computer slept', () => {
  const connection = connect();
  connection.start();
  lastSocket().receiveEvent('ready');
  jest.setSystemTime(Date.now() + 3_600_000);
  connection.checkNow();
  expect(FakeSocket.opened).toHaveLength(2);
  expect(connection.getStatus()).toBe('open');
});

test.each(['connecting', 'open'])('a lost network ends a socket that is %s', (status) => {
  const connection = connect();
  connection.start();
  if (status === 'open') lastSocket().receiveEvent('ready');
  expect(connection.getStatus()).toBe(status);
  connection.interrupt();
  expect(lastSocket().closed).toBe(true);
  expect(connection.getStatus()).toBe('waiting');
  connection.interrupt();
  jest.advanceTimersByTime(1_000);
  lastSocket().receiveEvent('ready');
  expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: true });
});

test.each(['stopped and started', 'moved to another network'])(
  'ready after it was %s is a resume',
  (reason) => {
    const connection = connect();
    connection.start();
    lastSocket().receiveEvent('ready');
    if (reason === 'moved to another network') connection.reconnect();
    else {
      connection.stop();
      connection.start();
    }
    lastSocket().receiveEvent('ready');
    expect(handlers.onReady).toHaveBeenLastCalledWith({ resumed: true });
  },
);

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

test('a hub that speaks every 5 seconds is asked again after 10 seconds of silence', () => {
  const onQuiet = jest.fn();
  const connection = createEventsConnection(() => url, { ...handlers, onQuiet });
  connection.start();
  lastSocket().receiveEvent('ready', { heartbeatSeconds: 5 });
  jest.advanceTimersByTime(9_000);
  lastSocket().receiveEvent('heartbeat');
  jest.advanceTimersByTime(9_999);
  expect(FakeSocket.opened).toHaveLength(1);
  jest.advanceTimersByTime(1);
  expect(FakeSocket.opened).toHaveLength(2);
  expect(onQuiet).toHaveBeenCalledTimes(1);
});
