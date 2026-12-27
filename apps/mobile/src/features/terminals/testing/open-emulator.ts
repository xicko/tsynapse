import { encodeBase64 } from '../connection/bytes';
import { createEmulator } from '../emulator/emulator';
import type { EmulatorCommand, EmulatorEvents, EmulatorSettings } from '../emulator/emulator-types';

import { createHost } from './create-host';

export const plainSettings: EmulatorSettings = {
  theme: {},
  focusColor: 'blue',
  fontSize: 13,
  label: 'Terminal on desk',
  touch: false,
  screenReader: false,
};

export function pressKey(
  field: HTMLElement,
  key: string,
  keyCode: number,
  held: KeyboardEventInit = {},
): KeyboardEvent {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...held });
  Object.defineProperty(event, 'keyCode', { value: keyCode });
  field.dispatchEvent(event);
  return event;
}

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
    onPicture: jest.fn(),
    onUnreadable: jest.fn(),
    onLink: jest.fn(),
    onTitle: jest.fn(),
    onLeave: jest.fn(),
  };
}

export function openEmulator(host = createHost(), chosen: Partial<EmulatorSettings> = {}) {
  const events = createEvents();
  const emulator = createEmulator(host, { ...plainSettings, ...chosen }, events);
  const run = (command: EmulatorCommand) => emulator.run(command);
  const settle = () => jest.advanceTimersByTimeAsync(500);
  const encode = (text: string) => encodeBase64(new TextEncoder().encode(text));
  const field = host.querySelector(chosen.touch ? 'input' : 'textarea');
  if (!field) throw new Error('The terminal has no text field');
  return {
    host,
    emulator,
    events,
    field,
    run,
    settle,
    begin: (stream: number, bytes = 0, modes?: string) =>
      run({
        do: 'begin',
        stream,
        replay: { bytes, complete: modes === undefined, modes: modes ?? '' },
      }),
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
