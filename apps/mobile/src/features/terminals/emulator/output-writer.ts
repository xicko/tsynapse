import type { Terminal } from '@xterm/xterm';

import type { Replay } from '../connection/notices';

const reportAfter = 32 * 1024;
const escapeByte = 0x1b;
const newlineByte = 0x0a;
const reset = '\x1bc';

type OutputWriter = {
  readonly begin: (stream: number, replay: Replay) => void;
  readonly write: (stream: number, bytes: Uint8Array) => void;
  readonly readsOldOutput: () => boolean;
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
  let old = false;
  let unreported = 0;

  function writeOld(output: string | Uint8Array, onDone?: () => void) {
    terminal.write('', () => (old = true));
    terminal.write(output, () => {
      old = false;
      onDone?.();
    });
  }

  function report(stream: number, count: number) {
    if (stream !== current) return;
    unreported += count;
    if (unreported < reportAfter) return;
    onWritten(stream, unreported);
    unreported = 0;
  }

  return {
    begin: (stream, { bytes, complete, modes }) => {
      if (stream !== current) unreported = 0;
      current = stream;
      seenBefore = bytes;
      isCut = !complete;
      writeOld(reset + modes);
    },
    write: (stream, bytes) => {
      if (stream !== current) return;
      const shown = isCut ? withoutBrokenStart(bytes) : bytes;
      const dropped = bytes.length - shown.length;
      const seen = Math.max(0, Math.min(seenBefore, bytes.length) - dropped);
      isCut = false;
      seenBefore -= Math.min(seenBefore, bytes.length);
      if (seen > 0) writeOld(shown.subarray(0, seen));
      terminal.write(shown.subarray(seen), () => report(stream, bytes.length));
    },
    readsOldOutput: () => old,
  };
}
