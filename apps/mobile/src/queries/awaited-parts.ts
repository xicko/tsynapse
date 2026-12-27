import { createContext, use, useId, useLayoutEffect, useState } from 'react';
import { createStore, useStore, type StoreApi } from 'zustand';

type Awaited = StoreApi<{ readonly ids: ReadonlySet<string> }>;

export const AwaitedParts = createContext<Awaited | undefined>(undefined);

export function useAwaitedParts() {
  const [parts] = useState(() =>
    createStore<{ ids: ReadonlySet<string> }>(() => ({ ids: new Set() })),
  );
  const count = useStore(parts, ({ ids }) => ids.size);
  return { parts, count };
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
