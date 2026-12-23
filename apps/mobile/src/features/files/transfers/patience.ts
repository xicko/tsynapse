import { isWorthRetrying } from '@/hub/failure';

import { throwIfAborted } from '../on-device/aborted';

const firstDelay = 1_000;
const longestDelay = 30_000;
const mostRefusals = 8;
const mostShortFailures = 3;

export type Alarm = {
  readonly ring: () => void;
  readonly sleep: (delay: number, signal: AbortSignal) => Promise<void>;
};

export function createAlarm(): Alarm {
  const sleepers = new Set<() => void>();
  return {
    ring: () => {
      for (const wake of [...sleepers]) wake();
    },
    sleep: async (delay, signal) => {
      throwIfAborted(signal);
      await new Promise<void>((resolve) => {
        const wake = () => {
          clearTimeout(timer);
          sleepers.delete(wake);
          signal.removeEventListener('abort', wake);
          resolve();
        };
        const timer = setTimeout(wake, delay);
        sleepers.add(wake);
        signal.addEventListener('abort', wake);
      });
      throwIfAborted(signal);
    },
  };
}

export type Patience = {
  readonly progressed: () => void;
  readonly canWaitAfter: (error: unknown) => Promise<boolean>;
};

type PatienceOptions = {
  readonly alarm: Alarm;
  readonly signal: AbortSignal;
  readonly onWaiting: () => void;
};

export function createPatience({ alarm, signal, onWaiting }: PatienceOptions): Patience {
  let failures = 0;
  let refusals = 0;
  return {
    progressed: () => {
      failures = 0;
      refusals = 0;
    },
    canWaitAfter: async (error) => {
      failures += 1;
      if (!isWorthRetrying(error)) refusals += 1;
      if (refusals > mostRefusals) return false;
      onWaiting();
      const delay = Math.min(longestDelay, firstDelay * 2 ** (failures - 1));
      await alarm.sleep(delay * (0.5 + Math.random() / 2), signal);
      return true;
    },
  };
}

type ShortPatienceOptions = Pick<PatienceOptions, 'alarm' | 'signal'> & {
  readonly onProgress: () => void;
};

export function createShortPatience({ alarm, signal, onProgress }: ShortPatienceOptions): Patience {
  let failures = 0;
  return {
    progressed: () => {
      failures = 0;
      onProgress();
    },
    canWaitAfter: async () => {
      failures += 1;
      if (failures >= mostShortFailures) return false;
      await alarm.sleep(firstDelay * failures, signal);
      return true;
    },
  };
}

type AskOptions = {
  readonly signal: AbortSignal;
  readonly patience: Patience;
  readonly isWorthRepeating?: (error: unknown) => boolean;
};

export async function untilAnswered<Result>(
  ask: () => Promise<Result>,
  { signal, patience, isWorthRepeating = isWorthRetrying }: AskOptions,
): Promise<Result> {
  for (;;) {
    throwIfAborted(signal);
    try {
      return await ask();
    } catch (error) {
      throwIfAborted(signal);
      if (!isWorthRepeating(error) || !(await patience.canWaitAfter(error))) throw error;
    }
  }
}
