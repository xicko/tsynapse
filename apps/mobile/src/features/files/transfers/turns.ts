import { throwIfAborted } from '../on-device/aborted';

export type Turns = {
  readonly take: (signal: AbortSignal) => Promise<() => void>;
};

export function createTurns(limit: number): Turns {
  const waiting: (() => void)[] = [];
  let taken = 0;

  function giveBack() {
    const next = waiting.shift();
    if (next) next();
    else taken -= 1;
  }

  async function handedOver(signal: AbortSignal): Promise<void> {
    await new Promise<void>((resolve, reject) => {
      const proceed = () => {
        signal.removeEventListener('abort', leave);
        resolve();
      };
      const leave = () => {
        waiting.splice(waiting.indexOf(proceed), 1);
        reject(new DOMException('The transfer was stopped.', 'AbortError'));
      };
      waiting.push(proceed);
      signal.addEventListener('abort', leave, { once: true });
    });
    if (signal.aborted) giveBack();
    throwIfAborted(signal);
  }

  return {
    take: async (signal) => {
      throwIfAborted(signal);
      if (taken < limit) taken += 1;
      else await handedOver(signal);
      return giveBack;
    },
  };
}
