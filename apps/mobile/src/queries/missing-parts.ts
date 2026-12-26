import type { UseQueryResult } from '@tanstack/react-query';
import { createContext, use, useEffect, useId, useState } from 'react';
import { createStore, useStore, type StoreApi } from 'zustand';

import { useHubMissing } from '@/events/connection-watch';
import { isUnreachable } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';

import { useLastingError } from './use-lasting-error';

type Told = { readonly what?: string; readonly retry?: () => unknown };
type ToldParts = Readonly<Record<string, Told>>;
type PageParts = StoreApi<ToldParts>;

export const PartsOfPage = createContext<PageParts | undefined>(undefined);

const nothingTold: ToldParts = {};

export const usePageParts = (): PageParts =>
  useState(() => createStore<ToldParts>(() => nothingTold))[0];

function useTell(tells: boolean, what?: string, retry?: () => unknown): void {
  const parts = use(PartsOfPage);
  const id = useId();

  useEffect(() => {
    if (!parts || !tells) return undefined;
    parts.setState({ [id]: { ...(what ? { what } : {}), ...(retry ? { retry } : {}) } });
    return () => parts.setState(({ [id]: _, ...others }) => others, true);
  }, [parts, id, tells, what, retry]);
}

type Part = Pick<UseQueryResult, 'data' | 'error' | 'refetch'>;

export function useTellMissing({ data, error, refetch }: Part, what: string): boolean {
  const lasting = useLastingError({ data, error });
  const isAway = useHubMissing() && isUnreachable(lasting);
  const misses = data === undefined && lasting !== null && !isMissing(lasting);
  useTell(misses && !isAway, what, refetch);
  return misses;
}

export function useSaysItself(fails: boolean): void {
  useTell(fails);
}

export function useMissingParts(parts: PageParts): ReadonlyMap<string, () => unknown> {
  const told = Object.values(useStore(parts));
  const saysItself = told.some(({ what }) => what === undefined);
  return new Map(
    saysItself
      ? []
      : told.flatMap(({ what, retry }) => (what && retry ? [[what, retry] as const] : [])),
  );
}
