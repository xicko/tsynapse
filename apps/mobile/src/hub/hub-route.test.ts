import { storage } from '@/storage/storage';
import { FakeSocket } from '@/testing/fake-socket';

import { createHubRoute } from './hub-route';
import { reportLate } from './traffic';

const usual = 'http://100.64.0.1:7420';
const other = 'http://[fd7a:115c:a1e0::1]:7420';
const me = { hubId: 'hub-1', hubAddresses: [usual, other] };
const original = globalThis.WebSocket;
const settle = (time = 0) => jest.advanceTimersByTimeAsync(time);

function socketAt(address: string): FakeSocket {
  const wanted = `${address.replace('http', 'ws')}/`;
  const socket = FakeSocket.opened.findLast(({ url }) => url.startsWith(wanted));
  if (!socket) throw new Error(`Nobody asked ${address}`);
  return socket;
}

const answerAt = (address: string, hubId = 'hub-1') =>
  socketAt(address).receiveEvent('ready', { hubId });

function openRoute(hubUrl = usual) {
  const route = createHubRoute(hubUrl);
  const stop = route.watch();
  return { route, stop };
}

function openLearned() {
  const opened = openRoute();
  opened.route.learn(me);
  return opened;
}

beforeEach(() => {
  jest.useFakeTimers();
  storage.clearAll();
  FakeSocket.opened = [];
  Object.assign(globalThis, { WebSocket: FakeSocket });
});
afterEach(() => {
  jest.useRealTimers();
  Object.assign(globalThis, { WebSocket: original });
});

test('changes to the other address when only that one answers, and back when it has to', async () => {
  const { route } = openLearned();
  const moved = jest.fn();
  route.subscribe(moved);
  void reportLate(`${usual}/api/v1/nodes`);
  answerAt(other);
  await settle(900);
  expect(route.address()).toBe(usual);
  await settle(100);
  expect(route.address()).toBe(other);
  expect(moved).toHaveBeenCalledTimes(1);
  expect(FakeSocket.opened.every(({ closed }) => closed)).toBe(true);

  void reportLate(`${other}/api/v1/nodes`);
  socketAt(other).drop();
  answerAt(usual);
  await settle();
  expect(route.address()).toBe(usual);
});

test('a hub that is only slow is not left', async () => {
  const { route } = openLearned();
  route.doubt();
  answerAt(other);
  await settle(500);
  answerAt(usual);
  await settle(5_000);
  expect(route.address()).toBe(usual);
});

test('another hub at the other address is never used', async () => {
  const { route } = openLearned();
  for (const hubId of ['hub-2', undefined]) {
    route.doubt();
    socketAt(other).receiveEvent('ready', { hubId });
    await settle(5_000);
    expect(route.address()).toBe(usual);
  }
});

test('stays when nobody answers, and looks again at the next doubt', async () => {
  const { route } = openLearned();
  route.doubt();
  route.doubt();
  expect(FakeSocket.opened).toHaveLength(2);
  await settle(4_000);
  expect(route.address()).toBe(usual);
  route.doubt();
  answerAt(other);
  await settle(1_000);
  expect(route.address()).toBe(other);
});

test('starts at the address that answered last, for this hub only', async () => {
  const { route, stop } = openLearned();
  route.doubt();
  answerAt(other);
  await settle(1_000);
  stop();
  expect(createHubRoute(usual).address()).toBe(other);
  expect(createHubRoute('http://100.64.0.9:7420').address()).toBe('http://100.64.0.9:7420');
});

test.each([
  ['a hub with https', 'https://hub.example.com', me.hubAddresses],
  ['a hub on this computer', 'http://127.0.0.1:7420', me.hubAddresses],
  [
    'an address outside the tailnet',
    usual,
    ['http://192.0.2.1:7420', 'http://100.128.0.1:7420', 'https://100.64.0.2', 'http://hub.test'],
  ],
])('%s is never exchanged', async (_, hubUrl, hubAddresses) => {
  const { route } = openRoute(hubUrl);
  route.learn({ hubId: 'hub-1', hubAddresses });
  route.doubt();
  await settle(5_000);
  expect(FakeSocket.opened).toHaveLength(0);
});

test('a search that is stopped changes nothing', async () => {
  const { route, stop } = openLearned();
  route.doubt();
  stop();
  await settle(5_000);
  expect(route.address()).toBe(usual);
  expect(FakeSocket.opened.every(({ closed }) => closed)).toBe(true);
});
