import { createContext, use, useId, useLayoutEffect, useState } from 'react';
import { createStore, useStore, type StoreApi } from 'zustand';

type Awaited = StoreApi<{ readonly ids: ReadonlySet<string> }>;

const createAwaited = (): Awaited =>
  createStore<{ ids: ReadonlySet<string> }>(() => ({ ids: new Set() }));
const nothingAbove = createAwaited();

export const AwaitedParts = createContext<Awaited | undefined>(undefined);
export const AwaitedAbove = createContext(nothingAbove);

export const useWhatIsAwaited = (): Awaited => useState(createAwaited)[0];

export function useAwaitedParts() {
  const parts = useWhatIsAwaited();
  const own = useStore(parts, ({ ids }) => ids.size);
  const above = useStore(use(AwaitedAbove), ({ ids }) => ids.size);
  return { parts, count: own + above };
}

export function useAwaited(isAwaited: boolean): void {
  const parts = use(AwaitedParts);
  const id = useId();

  useLayoutEffect(() => {
    if (!parts || !isAwaited) return undefined;
    parts.setState(({ ids }) => ({ ids: new Set([...ids, id]) }));
    return () =>
      parts.setState(({ ids }) => ({ ids: new Set([...ids].filter((one) => one !== id)) }));
  }, [parts, id, isAwaited]);
}
