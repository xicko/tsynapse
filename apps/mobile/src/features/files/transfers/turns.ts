import { throwIfAborted } from '../on-device/aborted';

const large = 32 << 20;

export type Turns = {
  readonly take: (sizeBytes: number, signal: AbortSignal) => Promise<() => void>;
};

type Limits = { readonly atOnce: number; readonly largeAtOnce: number };

type Waiting = { readonly isLarge: boolean; readonly proceed: () => void };

export function createTurns({ atOnce, largeAtOnce }: Limits): Turns {
  let waiting: readonly Waiting[] = [];
  let taken = 0;
  let takenByLarge = 0;

  const fits = (isLarge: boolean) => taken < atOnce && (!isLarge || takenByLarge < largeAtOnce);

  function begin(isLarge: boolean): () => void {
    taken += 1;
    if (isLarge) takenByLarge += 1;
    return () => {
      taken -= 1;
      if (isLarge) takenByLarge -= 1;
      const next = waiting.find((one) => !one.isLarge && fits(false)) ?? waiting[0];
      if (next && fits(next.isLarge)) next.proceed();
    };
  }

  async function handedOver(isLarge: boolean, signal: AbortSignal): Promise<() => void> {
    return new Promise<() => void>((resolve, reject) => {
      const forget = () => {
        waiting = waiting.filter((one) => one !== turn);
        signal.removeEventListener('abort', leave);
      };
      const leave = () => {
        forget();
        reject(new DOMException('The transfer was stopped.', 'AbortError'));
      };
      const turn: Waiting = {
        isLarge,
        proceed: () => {
          forget();
          resolve(begin(isLarge));
        },
      };
      waiting = [...waiting, turn];
      signal.addEventListener('abort', leave, { once: true });
    });
  }

  return {
    take: async (sizeBytes, signal) => {
      throwIfAborted(signal);
      const isLarge = sizeBytes > large;
      return fits(isLarge) ? begin(isLarge) : handedOver(isLarge, signal);
    },
  };
}
