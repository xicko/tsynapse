import { FakeSocket, lastSocket } from '@/testing/fake-socket';

import { fromCharacters } from './bytes';
import { hubLink } from './hub-link';
import { createTerminalConnection } from './terminal-connection';

const addressOf = ({ takeover }: { readonly takeover: boolean }) =>
  `ws://hub.test:7420/api/v1/terminals/one/stream?takeover=${takeover}`;
const size = { columns: 80, rows: 24 };
const original = globalThis.WebSocket;
const handlers = {
  onReplay: jest.fn(),
  onOutput: jest.fn(),
  stillExists: jest.fn<Promise<boolean>, []>(),
};

const socket = () => lastSocket('/terminals/one/stream');
const sockets = () => FakeSocket.opened.length;
const replay = (bytes = 0, complete = true, modes = '') =>
  socket().receive(JSON.stringify({ replay: { bytes, complete, modes } }));
const allow = (input: number) => socket().receive(JSON.stringify({ input }));
const output = (text: string) => socket().receive(fromCharacters(text).buffer);
const told = () =>
  socket().sent.map((sent): unknown => (typeof sent === 'string' ? JSON.parse(sent) : sent));
const settle = () => jest.advanceTimersByTimeAsync(0);

function start() {
  const connection = createTerminalConnection(hubLink(addressOf), handlers);
  connection.start(size);
  return connection;
}

function open() {
  const connection = start();
  replay();
  allow(1_048_576);
  return connection;
}

beforeEach(() => {
  jest.useFakeTimers();
  jest.resetAllMocks();
  jest.spyOn(Math, 'random').mockReturnValue(1);
  handlers.stillExists.mockResolvedValue(true);
  FakeSocket.opened = [];
  Object.assign(globalThis, { WebSocket: FakeSocket });
});
afterEach(() => {
  jest.restoreAllMocks();
  jest.useRealTimers();
  Object.assign(globalThis, { WebSocket: original });
});

describe('opening', () => {
  test('is done once the hub says what it replays, and then the size is told', () => {
    const connection = start();
    expect(socket().binaryType).toBe('arraybuffer');
    expect(connection.getState()).toEqual({ kind: 'connecting' });
    expect(told()).toEqual([]);
    replay(12);
    expect(connection.getState()).toEqual({ kind: 'open' });
    expect(handlers.onReplay).toHaveBeenCalledWith(1, { bytes: 12, complete: true, modes: '' });
    expect(told()).toEqual([size]);
  });

  test('tells the size that is right by then', () => {
    const connection = start();
    connection.resize({ columns: 100, rows: 30 });
    replay();
    expect(told()).toEqual([{ columns: 100, rows: 30 }]);
  });

  test('of a replay that was cut changes the size twice, so that a program draws again', () => {
    open();
    socket().drop();
    jest.advanceTimersByTime(1_000);
    replay(262_144, false);
    expect(told()).toEqual([{ columns: 80, rows: 23 }]);
    jest.advanceTimersByTime(150);
    expect(told()).toEqual([{ columns: 80, rows: 23 }, size]);
  });

  test('a new size in between replaces the second one', () => {
    const connection = start();
    replay(262_144, false);
    connection.resize({ columns: 50, rows: 1 });
    jest.advanceTimersByTime(1_000);
    expect(told()).toEqual([
      { columns: 80, rows: 23 },
      { columns: 50, rows: 1 },
    ]);
  });

  test('gives up on a hub that says nothing and tries again', async () => {
    const connection = start();
    jest.advanceTimersByTime(10_000);
    expect(connection.getState()).toEqual({ kind: 'waiting' });
    expect(socket().closed).toBe(true);
    await jest.advanceTimersByTimeAsync(1_000);
    expect(sockets()).toBe(2);
  });

  test('survives a browser that refuses the address', () => {
    Object.assign(globalThis, {
      WebSocket: function refuse() {
        throw new Error('SyntaxError');
      },
    });
    expect(start().getState()).toEqual({ kind: 'waiting' });
  });
});

describe('output', () => {
  test('is passed on in order, without the tests of the hub', () => {
    open();
    output('one');
    output('');
    output('two');
    expect(handlers.onOutput.mock.calls).toEqual([
      [1, fromCharacters('one')],
      [1, fromCharacters('two')],
    ]);
  });

  test('of a socket that was replaced is not shown any more', () => {
    const connection = open();
    const before = socket();
    connection.refresh();
    before.receive(fromCharacters('late').buffer);
    before.end(4004);
    expect(handlers.onOutput).not.toHaveBeenCalled();
    expect(connection.getState()).toEqual({ kind: 'connecting' });
  });

  test('is acknowledged only to the socket it came from', () => {
    const connection = open();
    output('hello');
    connection.acknowledge(1, 5);
    expect(told()).toEqual([size, { acknowledged: 5 }]);
    connection.refresh();
    connection.acknowledge(1, 5);
    replay(5);
    connection.acknowledge(1, 5);
    connection.acknowledge(2, 0);
    expect(told()).toEqual([size]);
    connection.acknowledge(2, 5);
    expect(told()).toEqual([size, { acknowledged: 5 }]);
  });
});

describe('input', () => {
  test('is sent while the terminal is open', () => {
    const connection = open();
    expect(connection.send(fromCharacters('ls\r'))).toBe(true);
    expect(socket().sent.at(-1)).toEqual(fromCharacters('ls\r'));
  });

  test('is refused at any other time instead of being typed later', () => {
    const connection = start();
    expect(connection.send(fromCharacters('rm'))).toBe(false);
    replay();
    socket().drop();
    expect(connection.send(fromCharacters('rm'))).toBe(false);
    jest.advanceTimersByTime(1_000);
    replay();
    expect(told()).toEqual([size]);
  });

  test('that is long goes out in parts the hub accepts', () => {
    const connection = open();
    const pasted = fromCharacters('0123456789'.repeat(20_000));
    connection.send(pasted);
    const parts = socket().sent.slice(1) as Uint8Array[];
    expect(parts.map(({ length }) => length)).toEqual([65_536, 65_536, 65_536, 3_392]);
    expect(parts.flatMap((part) => [...part])).toEqual([...pasted]);
  });

  test('waits in the app until the hub has room, and does not hold up anything else', () => {
    const connection = start();
    replay();
    expect(connection.send(fromCharacters('abcdef'))).toBe(true);
    connection.send(fromCharacters('gh'));
    expect(told()).toEqual([size]);
    output('drawn');
    connection.acknowledge(1, 5);
    connection.resize({ columns: 100, rows: 30 });
    const others = [size, { acknowledged: 5 }, { columns: 100, rows: 30 }];
    expect(told()).toEqual(others);
    allow(4);
    expect(told()).toEqual([...others, fromCharacters('abcd')]);
    allow(100);
    expect(told().slice(4)).toEqual([fromCharacters('ef'), fromCharacters('gh')]);
  });

  test('waits again on a new connection, whatever room the lost one had', () => {
    const connection = open();
    socket().drop();
    jest.advanceTimersByTime(1_000);
    replay();
    connection.send(fromCharacters('ls'));
    expect(told()).toEqual([size]);
    allow(100);
    expect(told()).toEqual([size, fromCharacters('ls')]);
  });

  test('that waited is not typed after the connection was lost', () => {
    const connection = start();
    replay();
    connection.send(fromCharacters('rm'));
    socket().drop();
    jest.advanceTimersByTime(1_000);
    replay();
    allow(100);
    expect(told()).toEqual([size]);
  });
});

describe('the size', () => {
  test('is told once per change and stays within what the hub accepts', () => {
    const connection = open();
    connection.resize(size);
    connection.resize({ columns: 0, rows: 5_000 });
    connection.resize({ columns: 1, rows: 1_000 });
    connection.resize({ columns: 90.7, rows: 30.2 });
    expect(told()).toEqual([size, { columns: 1, rows: 1_000 }, { columns: 90, rows: 30 }]);
  });
});

describe('a lost connection', () => {
  test('is made again, and waits longer after each failure up to half a minute', async () => {
    const connection = open();
    socket().drop();
    expect(connection.getState()).toEqual({ kind: 'waiting' });
    for (const delay of [1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000]) {
      const before = sockets();
      await jest.advanceTimersByTimeAsync(delay - 1);
      expect(sockets()).toBe(before);
      await jest.advanceTimersByTimeAsync(1);
      expect(sockets()).toBe(before + 1);
      socket().drop();
    }
    await jest.advanceTimersByTimeAsync(30_000);
    replay();
    socket().drop();
    const before = sockets();
    await jest.advanceTimersByTimeAsync(1_000);
    expect(sockets()).toBe(before + 1);
  });

  test('is noticed when even the tests of the hub stay away', () => {
    const connection = open();
    jest.advanceTimersByTime(60_000);
    output('');
    jest.advanceTimersByTime(74_999);
    expect(sockets()).toBe(1);
    jest.advanceTimersByTime(1);
    expect(sockets()).toBe(2);
    expect(connection.getState()).toEqual({ kind: 'connecting' });
  });

  test('is looked at when the page is shown again', () => {
    const connection = open();
    jest.advanceTimersByTime(34_000);
    connection.checkNow();
    expect(sockets()).toBe(1);
    jest.advanceTimersByTime(1_000);
    connection.checkNow();
    expect(sockets()).toBe(2);
    socket().drop();
    connection.checkNow();
    expect(sockets()).toBe(3);
  });

  test('is not made while the app is away, and at once when it is back', async () => {
    const connection = open();
    connection.setActive(false);
    expect(connection.getState()).toEqual({ kind: 'open' });
    socket().drop();
    connection.refresh();
    connection.checkNow();
    await jest.advanceTimersByTimeAsync(600_000);
    expect(sockets()).toBe(1);
    connection.setActive(true);
    expect(sockets()).toBe(2);
    connection.setActive(true);
    expect(sockets()).toBe(2);
  });

  test('that was being made when the app went away is dropped', () => {
    const connection = start();
    connection.setActive(false);
    expect(socket().closed).toBe(true);
    jest.advanceTimersByTime(600_000);
    expect(sockets()).toBe(1);
  });

  test('is replaced after the app was away, because it may be dead without a sign', () => {
    const connection = open();
    connection.setActive(false);
    connection.setActive(true);
    expect(sockets()).toBe(2);
  });
});

describe('a computer that went away', () => {
  const link = (node: string) => socket().receive(JSON.stringify({ node }));

  test('keeps the connection, takes no input, and is told the size', () => {
    const connection = open();
    link('away');
    expect(connection.getState()).toEqual({ kind: 'away' });
    expect(connection.send(fromCharacters('x'))).toBe(false);
    connection.resize({ columns: 100, rows: 30 });
    connection.acknowledge(1, 5);
    expect(told()).toEqual([size, { columns: 100, rows: 30 }, { acknowledged: 5 }]);
    link('linked');
    expect(connection.getState()).toEqual({ kind: 'open' });
    expect(connection.send(fromCharacters('y'))).toBe(true);
    expect(socket().sent.at(-1)).toEqual(fromCharacters('y'));
    expect(sockets()).toBe(1);
  });

  test('does not get later what waited for room when it left', () => {
    const connection = start();
    replay();
    connection.send(fromCharacters('rm -rf'));
    link('away');
    link('linked');
    allow(1_048_576);
    expect(told()).toEqual([size]);
  });

  test('may come back with another replay on the same connection', () => {
    open();
    link('away');
    replay(0, false, '\u001b[?1049h');
    link('linked');
    expect(handlers.onReplay).toHaveBeenCalledTimes(2);
    expect(handlers.onReplay).toHaveBeenLastCalledWith(1, {
      bytes: 0,
      complete: false,
      modes: '\u001b[?1049h',
    });
    expect(told()).toEqual([size, { columns: 80, rows: 23 }]);
  });

  test('does not hide that the hub is lost', () => {
    const connection = open();
    link('away');
    socket().drop();
    expect(connection.getState()).toEqual({ kind: 'waiting' });
    link('linked');
    expect(connection.getState()).toEqual({ kind: 'waiting' });
  });
});

describe('a terminal that may be in use on another device', () => {
  const takesOver = () => socket().url.endsWith('takeover=true');

  test('is taken when it was chosen here, and by no connection after that', () => {
    const connection = start();
    expect(takesOver()).toBe(true);
    socket().drop();
    jest.advanceTimersByTime(1_000);
    expect(takesOver()).toBe(true);
    replay();
    connection.refresh();
    expect(takesOver()).toBe(false);
    replay();
    socket().drop();
    jest.advanceTimersByTime(1_000);
    expect(takesOver()).toBe(false);
    connection.start({ columns: 40, rows: 12 });
    expect(takesOver()).toBe(false);
  });

  test('stays there when the app comes back, until the person takes it', () => {
    const connection = open();
    connection.setActive(false);
    connection.setActive(true);
    expect(sockets()).toBe(2);
    expect(takesOver()).toBe(false);
    socket().end(4001);
    expect(connection.getState()).toEqual({ kind: 'replaced' });
    connection.takeBack();
    expect(takesOver()).toBe(true);
    replay();
    connection.checkNow();
    connection.refresh();
    expect(takesOver()).toBe(false);
  });

  test('is not taken by a choice from before the app was away', () => {
    const connection = start();
    connection.setActive(false);
    connection.setActive(true);
    expect(takesOver()).toBe(false);
  });

  test('is not taken by a connection that only keeps it open', () => {
    createTerminalConnection(hubLink(addressOf), handlers).start(size, { takeover: false });
    expect(takesOver()).toBe(false);
  });
});

describe('the end', () => {
  test('of the shell keeps the exit code and connects no more', () => {
    const connection = open();
    socket().receive('{"exitCode":130}');
    socket().end(1000);
    expect(connection.getState()).toEqual({ kind: 'exited', exitCode: 130 });
    expect(socket().closed).toBe(true);
    connection.refresh();
    connection.takeBack();
    connection.start(size);
    connection.setActive(false);
    connection.setActive(true);
    jest.advanceTimersByTime(600_000);
    expect(sockets()).toBe(1);
  });

  test.each([
    [4004, 'gone'],
    [1008, 'refused'],
    [4001, 'replaced'],
  ])('with code %i is final', (code, kind) => {
    const connection = open();
    socket().end(code);
    connection.refresh();
    connection.checkNow();
    jest.advanceTimersByTime(600_000);
    expect(connection.getState()).toEqual({ kind });
    expect(sockets()).toBe(1);
  });

  test('a terminal that was opened elsewhere comes back only when asked', () => {
    const connection = open();
    socket().end(4001);
    connection.setActive(false);
    connection.setActive(true);
    expect(sockets()).toBe(1);
    connection.takeBack();
    expect(sockets()).toBe(2);
    replay(5);
    expect(connection.getState()).toEqual({ kind: 'open' });
  });

  test('a terminal the hub does not know any more is gone', async () => {
    handlers.stillExists.mockResolvedValue(false);
    const connection = start();
    socket().drop();
    await settle();
    expect(connection.getState()).toEqual({ kind: 'gone' });
    await jest.advanceTimersByTimeAsync(600_000);
    expect(sockets()).toBe(1);
  });

  test('is not concluded from a hub that does not answer', async () => {
    handlers.stillExists.mockRejectedValue(new Error('unreachable'));
    const connection = start();
    socket().drop();
    await jest.advanceTimersByTimeAsync(1_000);
    expect(sockets()).toBe(2);
    expect(connection.getState()).toEqual({ kind: 'connecting' });
  });

  test('is not concluded from an answer that came too late', async () => {
    let answer: (exists: boolean) => void = () => undefined;
    handlers.stillExists.mockImplementation(
      () =>
        new Promise((resolve) => {
          answer = resolve;
        }),
    );
    const connection = start();
    socket().drop();
    jest.advanceTimersByTime(1_000);
    replay();
    answer(false);
    await settle();
    expect(connection.getState()).toEqual({ kind: 'open' });
  });
});

test('stopping closes the socket and everything that waits', async () => {
  const connection = start();
  const changed = jest.fn();
  const unsubscribe = connection.subscribe(changed);
  replay(1, false);
  connection.stop();
  expect(socket().closed).toBe(true);
  await jest.advanceTimersByTimeAsync(600_000);
  expect(sockets()).toBe(1);
  expect(changed).toHaveBeenCalledTimes(2);
  unsubscribe();
  connection.start(size);
  expect(sockets()).toBe(2);
  expect(changed).toHaveBeenCalledTimes(2);
});

test('an emulator that starts again gets the replay again', () => {
  const connection = open();
  connection.start({ columns: 40, rows: 12 });
  replay(5);
  expect(sockets()).toBe(2);
  expect(told()).toEqual([{ columns: 40, rows: 12 }]);
});

test('text the hub never sends is ignored', () => {
  const connection = start();
  const replays = [
    '{"replay":{}}',
    '{"replay":{"bytes":"1"}}',
    '{"replay":{"bytes":1,"complete":true}}',
  ];
  for (const text of ['', '{', 'null', '[]', '{}', '{"input":"1"}', ...replays]) {
    socket().receive(text);
  }
  expect(connection.getState()).toEqual({ kind: 'connecting' });
});
