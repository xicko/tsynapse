import type { Replay } from './notices';

export function createOutputWatch(onNew: () => void) {
  let seenBefore = 0;
  return {
    replay: ({ bytes }: Pick<Replay, 'bytes'>) => {
      seenBefore = bytes;
    },
    output: ({ length }: Uint8Array) => {
      if (length > seenBefore) onNew();
      seenBefore = Math.max(0, seenBefore - length);
    },
  };
}
