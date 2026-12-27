import { use, useEffect, useRef, useState, useSyncExternalStore } from 'react';

import { PageIsShown } from '@/events/shown-age';

import { startOfDay } from './start-of-day';

const second = 1_000;
const halfAMinute = 30_000;

type Clock = {
  readonly listeners: Set<() => void>;
  readonly timer: ReturnType<typeof setInterval>;
};

const clocks = new Map<number, Clock>();

function startClock(interval: number): Clock {
  const listeners = new Set<() => void>();
  const tick = () => {
    for (const listener of listeners) listener();
  };
  const clock = { listeners, timer: setInterval(tick, interval) };
  clocks.set(interval, clock);
  return clock;
}

function followClock(interval: number, listener: () => void): () => void {
  const { listeners, timer } = clocks.get(interval) ?? startClock(interval);
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
    if (listeners.size > 0) return;
    clearInterval(timer);
    clocks.delete(interval);
  };
}

const followSlowly = (listener: () => void) => followClock(halfAMinute, listener);
export const everySecond = (listener: () => void) => followClock(second, listener);
const standStill = () => () => undefined;

export function useNow(interval = halfAMinute): number {
  const isShown = use(PageIsShown);
  const [now, setNow] = useState(() => Date.now());
  const readAt = useRef(now);

  useEffect(() => {
    if (!isShown) return undefined;
    const read = () => {
      readAt.current = Date.now();
      setNow(readAt.current);
    };
    if (Date.now() - readAt.current >= interval) read();
    return followClock(interval, read);
  }, [isShown, interval]);

  return now;
}

export function useClock<Told extends string | number | boolean | undefined>(
  tell: (now: number) => Told,
  follow = followSlowly,
): Told {
  const read = () => tell(Date.now());
  return useSyncExternalStore(use(PageIsShown) ? follow : standStill, read, read);
}

export const useToday = (): number => useClock((now) => startOfDay(now).getTime());
