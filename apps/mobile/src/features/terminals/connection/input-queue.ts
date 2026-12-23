import type { Bytes } from './bytes';

const largestMessage = 64 * 1024;

export type InputQueue = {
  readonly add: (bytes: Bytes) => void;
  readonly allow: (count: number) => void;
  readonly drop: () => void;
  readonly clear: () => void;
};

export function createInputQueue(send: (part: Bytes) => void): InputQueue {
  let waiting: readonly Bytes[] = [];
  let room = 0;

  function flush() {
    while (room > 0) {
      const [next, ...others] = waiting;
      if (!next) return;
      const part = next.slice(0, Math.min(room, largestMessage));
      const rest = next.subarray(part.length);
      waiting = rest.length > 0 ? [rest, ...others] : others;
      room -= part.length;
      send(part);
    }
  }

  return {
    add: (bytes) => {
      if (bytes.length > 0) waiting = [...waiting, bytes];
      flush();
    },
    allow: (count) => {
      room += count;
      flush();
    },
    drop: () => {
      waiting = [];
    },
    clear: () => {
      waiting = [];
      room = 0;
    },
  };
}
