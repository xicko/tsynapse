import { toBase64 } from '../connection/bytes';
import { createHost, installBrowser, resizeHost } from '../testing/create-host';

import { createEmulator } from './emulator';
import type { EmulatorCommand, EmulatorEvents, EmulatorSettings } from './emulator-types';

const settings: EmulatorSettings = {
  theme: {},
  focusColor: 'blue',
  fontSize: 13,
  label: 'Terminal on desk',
  touch: false,
  screenReader: false,
};
const noModifiers = { ctrl: false, alt: false, shift: false };

function createEvents(): jest.Mocked<EmulatorEvents> {
  return {
    onReady: jest.fn(),
    onResize: jest.fn(),
    onInput: jest.fn(),
    onBinary: jest.fn(),
    onWritten: jest.fn(),
    onSelection: jest.fn(),
    onCopy: jest.fn(),
    onPaste: jest.fn(),
    onLink: jest.fn(),
    onTitle: jest.fn(),
    onLeave: jest.fn(),
  };
}

function open(host = createHost(), chosen: Partial<EmulatorSettings> = {}) {
  const events = createEvents();
  const emulator = createEmulator(host, { ...settings, ...chosen }, events);
  const run = (command: EmulatorCommand) => emulator.run(command);
  const settle = () => jest.advanceTimersByTimeAsync(500);
  const encode = (text: string) => toBase64(new TextEncoder().encode(text));
  const field = host.querySelector('textarea');
  if (!field) throw new Error('The terminal has no text field');
  return {
    host,
    emulator,
    events,
    field,
    run,
    settle,
    begin: (stream: number, bytes = 0, complete = true) =>
      run({ do: 'begin', stream, replay: { bytes, complete } }),
    print: async (stream: number, text: string) => {
      run({ do: 'write', stream, base64: encode(text) });
      await settle();
    },
    typed: () => events.onInput.mock.calls.map(([text]) => text),
    screen: () => {
      run({ do: 'copy' });
      const rows = host.querySelectorAll('.xterm-rows > div');
      return Array.from(rows, (row) => row.textContent.trimEnd()).filter(Boolean);
    },
  };
}

beforeAll(installBrowser);
beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

describe('the size', () => {
  test('is reported once it is known, and after each change', async () => {
    const host = createHost(0, 0);
    const { events, settle } = open(host);
    await settle();
    expect(events.onReady).not.toHaveBeenCalled();
    resizeHost(host, 80, 24);
    await settle();
    expect(events.onReady).toHaveBeenCalledWith({ columns: 80, rows: 24 });
    resizeHost(host, 40, 12);
    resizeHost(host, 50, 12);
    await settle();
    resizeHost(host, 50, 12);
    await settle();
    expect(events.onResize.mock.calls).toEqual([[{ columns: 50, rows: 12 }]]);
  });

  test('of a hidden terminal stays what it was', async () => {
    const { host, events, settle } = open();
    resizeHost(host, 0, 0);
    await settle();
    expect(events.onResize).not.toHaveBeenCalled();
  });
});

describe('output', () => {
  test('is shown and reported once enough of it was', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, 'hello');
    expect(terminal.screen()).toEqual(['hello']);
    expect(terminal.events.onWritten).not.toHaveBeenCalled();
    await terminal.print(1, 'x'.repeat(32 * 1024));
    expect(terminal.events.onWritten.mock.calls).toEqual([[1, 32 * 1024 + 5]]);
  });

  test('of an older stream is dropped and not reported', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, 'x'.repeat(20 * 1024));
    terminal.begin(2);
    await terminal.print(1, 'y'.repeat(20 * 1024));
    await terminal.print(2, 'z'.repeat(20 * 1024));
    expect(terminal.events.onWritten).not.toHaveBeenCalled();
    expect(terminal.screen().join('')).toMatch(/^z+$/);
  });

  test('may split a character and an escape sequence between two frames', async () => {
    const terminal = open();
    terminal.begin(1);
    const bytes = new TextEncoder().encode('\x1b[1mé\x1b[0m!');
    for (const byte of bytes) {
      terminal.run({ do: 'write', stream: 1, base64: toBase64(Uint8Array.of(byte)) });
    }
    await terminal.settle();
    expect(terminal.screen()).toEqual(['é!']);
  });
});

describe('a new stream', () => {
  test('starts from a clean terminal', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, 'old\x1b[?1049h\x1b[?1hfull screen');
    terminal.begin(2, 3);
    await terminal.print(2, 'old');
    expect(terminal.screen()).toEqual(['old']);
    terminal.run({ do: 'press', key: 'up', modifiers: noModifiers });
    expect(terminal.typed()).toEqual(['\x1b[A']);
  });

  test('that was cut keeps the modes and starts at the first whole sequence', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, '\x1b[?1hold');
    terminal.begin(2, 14, false);
    await terminal.print(2, '8;5;12mnew\nnext');
    expect(terminal.screen()).toEqual(['next']);
    terminal.run({ do: 'press', key: 'up', modifiers: noModifiers });
    expect(terminal.typed()).toEqual(['\x1bOA']);
  });
});

describe('questions of programs', () => {
  const question = '\x1b[c';
  const answer = '\x1b[?1;2c';

  test('are answered the first time', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, question);
    expect(terminal.events.onInput.mock.calls).toEqual([[answer, true]]);
  });

  test('are not answered again in a replay, only those that come after it', async () => {
    const terminal = open();
    terminal.begin(1, 6);
    await terminal.print(1, question + question + question);
    expect(terminal.typed()).toEqual([answer]);
    await terminal.print(1, question);
    expect(terminal.typed()).toEqual([answer, answer]);
  });

  test('stay unanswered when the replay comes in parts', async () => {
    const terminal = open();
    terminal.begin(1, 6);
    await terminal.print(1, question);
    await terminal.print(1, question);
    expect(terminal.typed()).toEqual([]);
    await terminal.print(1, question);
    expect(terminal.typed()).toEqual([answer]);
  });

  test('are answered again after a replay that never came to its end', async () => {
    const terminal = open();
    terminal.begin(1, 600);
    await terminal.print(1, question);
    terminal.begin(2, 0);
    await terminal.print(2, question);
    expect(terminal.typed()).toEqual([answer]);
  });
});

describe('output that is not trusted', () => {
  test('cannot write to the clipboard', async () => {
    const terminal = open();
    const writeText = jest.fn();
    Object.assign(navigator, { clipboard: { writeText } });
    terminal.begin(1);
    await terminal.print(1, `\x1b]52;c;${btoa('rm -rf /')}\x07done`);
    expect(terminal.screen()).toEqual(['done']);
    expect(writeText).not.toHaveBeenCalled();
    expect(terminal.events.onCopy).not.toHaveBeenCalled();
    expect(terminal.typed()).toEqual([]);
  });

  test('cannot have its title typed into the shell', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, '\x1b]2;rm -rf /\r\x07\x1b[21t\x1b[20t');
    expect(terminal.typed()).toEqual([]);
  });

  test('sets the title a few times a second at most', async () => {
    const terminal = open();
    terminal.begin(1);
    const titles = Array.from({ length: 50 }, (_, index) => `\x1b]0;title ${index}\x07`);
    await terminal.print(1, titles.join(''));
    expect(terminal.events.onTitle.mock.calls).toEqual([['title 49']]);
  });
});

describe('input', () => {
  test('of the key bar is exact and follows the cursor mode of the program', async () => {
    const terminal = open();
    terminal.begin(1);
    terminal.run({ do: 'press', key: 'left', modifiers: noModifiers });
    await terminal.print(1, '\x1b[?1h');
    terminal.run({ do: 'press', key: 'left', modifiers: noModifiers });
    terminal.run({ do: 'press', key: 'left', modifiers: { ...noModifiers, ctrl: true } });
    terminal.run({ do: 'insert', text: '|' });
    expect(terminal.events.onInput.mock.calls).toEqual([
      ['\x1b[D', false],
      ['\x1bOD', false],
      ['\x1b[1;5D', false],
      ['|', false],
    ]);
  });

  test('of a paste is wrapped when the program asked for it', async () => {
    const terminal = open();
    terminal.begin(1);
    terminal.run({ do: 'paste', text: 'one\ntwo' });
    await terminal.print(1, '\x1b[?2004h');
    terminal.run({ do: 'paste', text: 'one\ntwo' });
    expect(terminal.events.onInput.mock.calls).toEqual([
      ['one\rtwo', false],
      ['\x1b[200~one\rtwo\x1b[201~', false],
    ]);
  });

  test('from the clipboard is handed over instead of being typed', () => {
    const { field, events } = open();
    const event = Object.assign(new Event('paste', { bubbles: true, cancelable: true }), {
      clipboardData: { getData: () => 'one\ntwo' },
    });
    field.dispatchEvent(event);
    expect(events.onPaste).toHaveBeenCalledWith('one\ntwo');
    expect(event.defaultPrevented).toBe(true);
    expect(events.onInput).not.toHaveBeenCalled();
  });

  test('is still possible while a replay runs', () => {
    const terminal = open();
    terminal.begin(1, 6);
    terminal.run({ do: 'press', key: 'escape', modifiers: noModifiers });
    expect(terminal.typed()).toEqual(['\x1b']);
  });
});

describe('the keyboard', () => {
  const press = (field: HTMLElement, code: string, keyCode: number, init: KeyboardEventInit) => {
    const event = new KeyboardEvent('keydown', { code, bubbles: true, cancelable: true, ...init });
    Object.defineProperty(event, 'keyCode', { value: keyCode });
    field.dispatchEvent(event);
    return event;
  };

  test('types, and Ctrl+C interrupts also with a selection', async () => {
    const terminal = open();
    terminal.begin(1);
    await terminal.print(1, 'hello');
    press(terminal.field, 'KeyA', 65, { key: 'a' });
    press(terminal.field, 'KeyC', 67, { key: 'c', ctrlKey: true });
    expect(terminal.typed()).toEqual(['a', '\x03']);
  });

  test('has a way out that no program sees', () => {
    const { field, events } = open();
    const event = press(field, 'KeyL', 76, { key: 'L', ctrlKey: true, shiftKey: true });
    expect(events.onLeave).toHaveBeenCalledTimes(1);
    expect(event.defaultPrevented).toBe(true);
    expect(events.onInput).not.toHaveBeenCalled();
  });

  test('copies nothing without a selection', () => {
    const { field, events } = open();
    press(field, 'KeyC', 67, { key: 'C', ctrlKey: true, shiftKey: true });
    expect(events.onCopy).not.toHaveBeenCalled();
    expect(events.onInput).not.toHaveBeenCalled();
  });
});

test('the text field has the name of the terminal', () => {
  const { field, emulator } = open();
  expect(field.getAttribute('aria-label')).toBe('Terminal on desk');
  emulator.apply({ ...settings, label: 'Terminal on laptop' });
  expect(field.getAttribute('aria-label')).toBe('Terminal on laptop');
});

test('after it was disposed nothing is reported any more', async () => {
  const { host, emulator, events, run, settle } = open();
  run({ do: 'begin', stream: 1, replay: { bytes: 0, complete: true } });
  run({ do: 'write', stream: 1, base64: btoa('x'.repeat(40_000)) });
  emulator.dispose();
  resizeHost(host, 20, 20);
  await settle();
  expect(events.onResize).not.toHaveBeenCalled();
  expect(events.onTitle).not.toHaveBeenCalled();
  expect(host.children).toHaveLength(0);
});
