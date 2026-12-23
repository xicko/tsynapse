import type { Terminal } from '@xterm/xterm';

import type { Replay } from '../connection/notices';

const reportAfter = 32 * 1024;
const escapeByte = 0x1b;
const newlineByte = 0x0a;
const encoder = new TextEncoder();
const reset = encoder.encode('\x1bc');
const clear = encoder.encode('\x18\x1b[m\x1b[H\x1b[2J\x1b[3J');

type OutputWriter = {
  readonly begin: (stream: number, replay: Replay) => void;
  readonly write: (stream: number, bytes: Uint8Array) => void;
  readonly isReplaying: () => boolean;
};

function withoutBrokenStart(bytes: Uint8Array): Uint8Array {
  const start = bytes.findIndex((byte) => byte === escapeByte || byte === newlineByte);
  return start === -1 ? bytes : bytes.subarray(start);
}

export function createOutputWriter(
  terminal: Terminal,
  onWritten: (stream: number, count: number) => void,
): OutputWriter {
  let current = 0;
  let seenBefore = 0;
  let isCut = false;
  let replaying = false;
  let unreported = 0;

  function report(stream: number, count: number) {
    if (stream !== current) return;
    unreported += count;
    if (unreported < reportAfter) return;
    onWritten(stream, unreported);
    unreported = 0;
  }

  function put(stream: number, bytes: Uint8Array, endsReplay: boolean) {
    const shown = isCut ? withoutBrokenStart(bytes) : bytes;
    isCut = false;
    terminal.write(shown, () => {
      if (stream === current && endsReplay) replaying = false;
      report(stream, bytes.length);
    });
  }

  return {
    begin: (stream, { bytes, complete }) => {
      current = stream;
      seenBefore = bytes;
      isCut = !complete;
      unreported = 0;
      terminal.write(complete ? reset : clear, () => {
        if (stream === current) replaying = bytes > 0;
      });
    },
    write: (stream, bytes) => {
      if (stream !== current) return;
      const old = Math.min(seenBefore, bytes.length);
      seenBefore -= old;
      if (old > 0) put(stream, bytes.subarray(0, old), seenBefore === 0);
      if (old < bytes.length) put(stream, bytes.subarray(old), false);
    },
    isReplaying: () => replaying,
  };
}
