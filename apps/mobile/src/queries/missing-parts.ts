import type { UseQueryResult } from '@tanstack/react-query';
import { createContext, use, useEffect, useId, useState } from 'react';
import { createStore, useStore, type StoreApi } from 'zustand';

import { useHubMissing } from '@/events/connection-watch';
import { isRefused, isUnreachable } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';

import { useAwaited } from './awaited-parts';
import { useLastingError } from './use-lasting-error';

type Told = { readonly what: string; readonly retry: () => unknown };
type ToldParts = {
  readonly missing: Readonly<Record<string, Told>>;
  readonly said: readonly string[];
};
export type PageParts = StoreApi<ToldParts>;

const createParts = (): PageParts => createStore<ToldParts>(() => ({ missing: {}, said: [] }));

export const abovePages = createParts();

export const PartsOfPage = createContext<PageParts | undefined>(undefined);

export const usePageParts = (): PageParts => useState(createParts)[0];

export function hearFailure(parts: PageParts, id: string): () => void {
  parts.setState(({ said }) => ({ said: [...said, id] }));
  return () => parts.setState(({ said }) => ({ said: said.filter((other) => other !== id) }));
}

type Part = Pick<UseQueryResult, 'data' | 'error' | 'isLoading'> & {
  readonly refetch: () => unknown;
};

export function useTellMissing(
  { data, error, refetch, isLoading }: Part,
  what: string,
  isExpected = true,
): boolean {
  const parts = use(PartsOfPage);
  const id = useId();
  const lasting = useLastingError({ data, error });
  const isAway = useHubMissing() && isUnreachable(lasting);
  const misses = data === undefined && lasting !== null && !isMissing(lasting);
  useAwaited(isLoading && isExpected);
  const tells = misses && isExpected && !isAway && !isRefused(lasting);

  useEffect(() => {
    if (!parts || !tells) return undefined;
    parts.setState(({ missing }) => ({ missing: { ...missing, [id]: { what, retry: refetch } } }));
    return () => parts.setState(({ missing: { [id]: _, ...others } }) => ({ missing: others }));
  }, [parts, id, tells, what, refetch]);
  return misses;
}

export function useMissingParts(parts: PageParts): ReadonlyMap<string, () => unknown> {
  const missing = useStore(parts, (state) => state.missing);
  const said = useStore(parts, (state) => state.said);
  const isCovered = useStore(abovePages, (above) => above.said.length > 0);
  if (isCovered || said.length > 0) return new Map();
  return new Map(Object.values(missing).map(({ what, retry }) => [what, retry] as const));
}
