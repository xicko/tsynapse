import type { UseQueryResult } from '@tanstack/react-query';
import { createContext, use, useEffect, useId, useLayoutEffect, useState } from 'react';
import { createStore, useStore, type StoreApi } from 'zustand';

import { useHubMissing } from '@/events/connection-watch';
import { isRefused, isUnreachable } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';

import { useAwaited } from './awaited-parts';
import { useTakesLong } from './takes-long';
import { useLastingError } from './use-lasting-error';

type Told = {
  readonly what: string;
  readonly retry: () => unknown;
  readonly isLate: boolean;
};
type ToldParts = {
  readonly missing: Readonly<Record<string, Told>>;
  readonly said: readonly string[];
  readonly pictures: readonly string[];
  readonly waits: readonly string[];
  readonly isSeen: boolean;
};
export type PageParts = StoreApi<ToldParts>;

const createParts = (): PageParts =>
  createStore<ToldParts>(() => ({ missing: {}, said: [], pictures: [], waits: [], isSeen: false }));

export const abovePages = createParts();

export const PartsOfPage = createContext<PageParts | undefined>(undefined);

export const usePageParts = (): PageParts => useState(createParts)[0];

export function hearFailure(parts: PageParts, id: string): () => void {
  parts.setState(({ said }) => ({ said: [...said, id] }));
  return () => parts.setState(({ said }) => ({ said: said.filter((other) => other !== id) }));
}

export function useTellSeen(isSeen: boolean): void {
  const parts = use(PartsOfPage);

  useEffect(() => {
    if (isSeen) parts?.setState({ isSeen });
  }, [parts, isSeen]);
}

export function useIsPageSeen(): boolean {
  return useStore(use(PartsOfPage) ?? abovePages, ({ isSeen }) => isSeen);
}

export function useTellWaiting(isWaiting: boolean): void {
  const parts = use(PartsOfPage);
  const id = useId();
  const isLong = useTakesLong(isWaiting);
  const isWorthWaiting = isWaiting && !isLong;

  useLayoutEffect(() => {
    if (!parts || !isWorthWaiting) return undefined;
    parts.setState(({ waits }) => ({ waits: [...waits, id] }));
    return () => parts.setState(({ waits }) => ({ waits: waits.filter((other) => other !== id) }));
  }, [parts, id, isWorthWaiting]);
}

export function useIsFirstOfPage(): boolean {
  const parts = use(PartsOfPage);
  const id = useId();

  useLayoutEffect(() => {
    if (!parts) return undefined;
    parts.setState(({ pictures }) => ({ pictures: [...pictures, id] }));
    return () =>
      parts.setState(({ pictures }) => ({ pictures: pictures.filter((other) => other !== id) }));
  }, [parts, id]);

  return useStore(parts ?? abovePages, ({ pictures }) => pictures[0] === id);
}

type Part = Pick<UseQueryResult, 'data' | 'error' | 'isLoading'> & {
  readonly refetch: () => unknown;
  readonly holdsPage?: boolean;
};

export function useTellMissing(
  { data, error, refetch, isLoading, holdsPage = true }: Part,
  what: string,
  isExpected = true,
): boolean {
  const parts = use(PartsOfPage);
  const id = useId();
  const lasting = useLastingError({ data, error });
  const isHubMissing = useHubMissing();
  const isAway = isHubMissing && isUnreachable(lasting);
  const misses = data === undefined && lasting !== null && !isMissing(lasting);
  useAwaited(isLoading && isExpected && holdsPage);
  const isLate = useTakesLong(isLoading && isExpected && !isHubMissing);
  const tells = isLate || (misses && isExpected && !isAway && !isRefused(lasting));

  useEffect(() => {
    if (!parts || !tells) return undefined;
    parts.setState(({ missing }) => ({
      missing: { ...missing, [id]: { what, retry: refetch, isLate } },
    }));
    return () => parts.setState(({ missing: { [id]: _, ...others } }) => ({ missing: others }));
  }, [parts, id, tells, isLate, what, refetch]);
  return misses;
}

const nothingMissing: readonly Told[] = [];

export function useMissingParts(parts: PageParts): readonly Told[] {
  const missing = useStore(parts, (state) => state.missing);
  const isAnswered = useStore(parts, ({ said, waits }) => said.length > 0 || waits.length > 0);
  const isCovered = useStore(abovePages, (above) => above.said.length > 0);
  return isCovered || isAnswered ? nothingMissing : Object.values(missing);
}
