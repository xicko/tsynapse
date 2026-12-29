import { FakeSocket, lastSocket } from '@/testing/fake-socket';

import { encodeBase64 } from '../connection/bytes';
import { hubLink } from '../connection/hub-link';
import { pressModifier } from '../key-bar/holds';

import { createTerminalSession } from './terminal-session';

const link = hubLink(() => 'ws://hub.test:7420/api/v1/terminals/one/stream');
const size = { columns: 80, rows: 24 };
const original = globalThis.WebSocket;
const run = jest.fn();
const onNews = jest.fn();

function openSession() {
  const session = createTerminalSession({
    link,
    stillExists: () => Promise.resolve(true),
    onNews,
  });
  session.view.current = { run };
  return session;
}

function start() {
  const session = openSession();
  session.start(size);
  lastSocket('/stream').receive('{"replay":{"bytes":0,"complete":true,"modes":""}}');
  lastSocket('/stream').receive('{"input":1048576}');
  run.mockClear();
  return session;
}

const typed = () =>
  lastSocket('/stream')
    .sent.filter((sent) => sent instanceof Uint8Array)
    .map((bytes) => new TextDecoder().decode(bytes));

beforeEach(() => {
  jest.useFakeTimers();
  run.mockReset();
  FakeSocket.opened = [];
  Object.assign(globalThis, { WebSocket: FakeSocket });
});
afterEach(() => {
  jest.useRealTimers();
  Object.assign(globalThis, { WebSocket: original });
});

test('nothing is asked of the emulator before it is there', () => {
  const session = openSession();
  session.run({ do: 'focus' });
  session.insert('|');
  expect(run).not.toHaveBeenCalled();
  expect(FakeSocket.opened).toHaveLength(0);
  session.start(size);
  session.run({ do: 'focus' });
  expect(run).toHaveBeenCalledWith({ do: 'focus' });
});

test('output reaches the emulator with the stream it belongs to', () => {
  start();
  const bytes = new Uint8Array([0, 27, 255]);
  lastSocket('/stream').receive(bytes.buffer);
  expect(run).toHaveBeenCalledWith({ do: 'write', stream: 1, base64: encodeBase64(bytes) });
});

describe('a modifier of the key bar', () => {
  test('pressed once changes the next letter only', () => {
    const session = start();
    pressModifier(session.holds, 'ctrl');
    session.receiveInput('c', true);
    session.receiveInput('c', true);
    expect(typed()).toEqual(['\x03', 'c']);
  });

  test('pressed twice stays until it is pressed again', () => {
    const session = start();
    pressModifier(session.holds, 'alt');
    pressModifier(session.holds, 'alt');
    session.receiveInput('b', true);
    session.receiveInput('f', true);
    pressModifier(session.holds, 'alt');
    session.receiveInput('f', true);
    expect(typed()).toEqual(['\x1bb', '\x1bf', 'f']);
  });

  test('changes a key of the bar, and is used up by it', () => {
    const session = start();
    pressModifier(session.holds, 'ctrl');
    session.press('left');
    session.press('tab', true);
    expect(run.mock.calls).toEqual([
      [{ do: 'press', key: 'left', modifiers: { ctrl: true, alt: false, shift: false } }],
      [{ do: 'press', key: 'tab', modifiers: { ctrl: false, alt: false, shift: true } }],
    ]);
  });

  test('changes a symbol of the bar', () => {
    const session = start();
    pressModifier(session.holds, 'ctrl');
    session.insert('/');
    session.insert('/');
    expect(run.mock.calls).toEqual([
      [{ do: 'insert', text: '\x1f' }],
      [{ do: 'insert', text: '/' }],
    ]);
  });

  test('waits while a whole word or an answer of the emulator passes', () => {
    const session = start();
    pressModifier(session.holds, 'ctrl');
    session.receiveInput('word', true);
    session.receiveInput('x', false);
    expect(typed()).toEqual(['word', 'x']);
    expect(session.holds.getState().ctrl).toBe('once');
  });
});

test('text goes out as UTF-8, and old mouse reports byte by byte', () => {
  const session = start();
  session.receiveInput('é', true);
  session.receiveBinary('\x1b[M\xff');
  const sent = lastSocket('/stream').sent.slice(1);
  expect(sent).toEqual([new Uint8Array([0xc3, 0xa9]), new Uint8Array([27, 91, 77, 255])]);
});
