import { FakeSocket } from '@/testing/fake-socket';

import { createLiveConnection } from './live-connection';

const original = globalThis.WebSocket;
const onFrame = jest.fn();
const onLost = jest.fn();

const connect = () => {
  const connection = createLiveConnection(() => 'ws://hub.test/live', { onFrame, onLost });
  connection.start();
  return connection;
};
const last = () => {
  const socket = FakeSocket.opened.at(-1);
  if (!socket) throw new Error('No socket was opened');
  return socket;
};
const sockets = () => FakeSocket.opened.length;
const greet = () => last().receive('{"type":"snapshot"}');

beforeEach(() => {
  jest.useFakeTimers();
  jest.clearAllMocks();
  jest.spyOn(Math, 'random').mockReturnValue(1);
  FakeSocket.opened = [];
  Object.assign(globalThis, { WebSocket: FakeSocket });
});
afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
  Object.assign(globalThis, { WebSocket: original });
});

test('frames arrive, and what is not known is left out', () => {
  connect();
  greet();
  last().receive('{"type":"heartbeat"}');
  expect(onFrame.mock.calls).toEqual([[{ type: 'snapshot', blocks: [], ended: [] }]]);
});

test('a computer that says nothing yet does not cost the connection', () => {
  connect();
  last().accept();
  jest.advanceTimersByTime(70_000);
  expect(sockets()).toBe(1);
  last().receive('{"type":"heartbeat"}');
  jest.advanceTimersByTime(70_000);
  expect(sockets()).toBe(1);
  jest.advanceTimersByTime(5_000);
  expect(sockets()).toBe(2);
});

test('a hub that refuses is asked less and less often', () => {
  connect();
  const waits = [1, 2, 4, 8, 16, 32, 60, 60].map((seconds) => {
    const before = sockets();
    last().end(1006);
    jest.advanceTimersByTime(seconds * 1_000 - 1);
    const isEarly = sockets() > before;
    jest.advanceTimersByTime(1);
    return !isEarly && sockets() === before + 1;
  });
  expect(waits).toEqual(waits.map(() => true));
});

test('a computer that is too old is not asked again before the next turn', () => {
  const connection = connect();
  last().accept();
  last().end(4004);
  connection.checkNow();
  connection.refresh();
  jest.advanceTimersByTime(600_000);
  expect(sockets()).toBe(1);
  connection.stop();
  connection.start();
  expect(sockets()).toBe(2);
});

test('a lost connection comes back, at once when the hub is heard again', () => {
  const connection = connect();
  greet();
  onLost.mockClear();
  last().drop();
  expect(onLost).toHaveBeenCalled();
  connection.checkNow();
  expect(sockets()).toBe(2);
  greet();
  connection.checkNow();
  expect(sockets()).toBe(2);
});

test('nothing arrives and nothing is opened after the end', () => {
  const connection = connect();
  greet();
  const socket = last();
  connection.stop();
  expect(socket.closed).toBe(true);
  socket.receive('{"type":"snapshot"}');
  socket.end(1000);
  jest.advanceTimersByTime(600_000);
  expect(onFrame).toHaveBeenCalledTimes(1);
  expect(sockets()).toBe(1);
});

test('without a network the connection waits, and another network gets a new one', () => {
  const connection = connect();
  greet();
  connection.refresh();
  expect(sockets()).toBe(2);
  greet();
  connection.interrupt();
  expect(last().closed).toBe(true);
  jest.advanceTimersByTime(1_000);
  expect(sockets()).toBe(3);
});
