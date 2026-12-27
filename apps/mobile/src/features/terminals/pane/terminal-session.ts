import type { RefObject } from 'react';

import { fromCharacters, encodeBase64 } from '../connection/bytes';
import { createOutputWatch } from '../connection/new-output';
import {
  createTerminalConnection,
  type StreamAddress,
  type TerminalConnection,
  type TerminalSize,
} from '../connection/terminal-connection';
import type { EmulatorCommand, EmulatorHandle } from '../emulator/emulator-types';
import { isOneCharacter, withModifiers, type SpecialKey } from '../emulator/key-sequence';
import { createHolds, takeModifiers, type HoldsStore } from '../key-bar/holds';

import { tellOfSkippedOutput } from './skipped-output';

const encoder = new TextEncoder();

type SessionOptions = {
  readonly addressOf: StreamAddress;
  readonly stillExists: () => Promise<boolean>;
  readonly onNews: () => void;
};

export type TerminalSession = {
  readonly view: RefObject<EmulatorHandle | null>;
  readonly connection: TerminalConnection;
  readonly holds: HoldsStore;
  readonly run: (command: EmulatorCommand) => void;
  readonly start: (size: TerminalSize) => void;
  readonly press: (key: SpecialKey, shift?: boolean) => void;
  readonly insert: (text: string) => void;
  readonly receiveInput: (text: string, typed: boolean) => void;
  readonly receiveBinary: (characters: string) => void;
};

export function createTerminalSession({
  addressOf,
  stillExists,
  onNews,
}: SessionOptions): TerminalSession {
  const view: RefObject<EmulatorHandle | null> = { current: null };
  const holds = createHolds();
  let ready = false;
  const run = (command: EmulatorCommand) => {
    if (ready) view.current?.run(command);
  };
  const watch = createOutputWatch(onNews);
  const connection = createTerminalConnection(addressOf, {
    stillExists,
    onReplay: (stream, replay) => {
      watch.replay(replay);
      run({ do: 'begin', stream, replay });
      tellOfSkippedOutput(replay);
    },
    onOutput: (stream, bytes) => {
      watch.output(bytes);
      run({ do: 'write', stream, base64: encodeBase64(bytes) });
    },
  });
  return {
    view,
    connection,
    holds,
    run,
    start: (size) => {
      ready = true;
      connection.start(size);
    },
    press: (key, shift = false) =>
      run({ do: 'press', key, modifiers: { ...takeModifiers(holds), shift } }),
    insert: (text) => run({ do: 'insert', text: withModifiers(text, takeModifiers(holds)) }),
    receiveInput: (text, typed) => {
      const input =
        typed && isOneCharacter(text) ? withModifiers(text, takeModifiers(holds)) : text;
      connection.send(new Uint8Array(encoder.encode(input)));
    },
    receiveBinary: (characters) => connection.send(fromCharacters(characters)),
  };
}
