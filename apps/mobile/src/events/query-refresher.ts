import {
  focusManager,
  hashKey,
  type QueryClient,
  type QueryKey,
  type InvalidateQueryFilters,
} from '@tanstack/react-query';
import { Platform } from 'react-native';

import type { Turns } from '@/queries/turns';

export type QueryRefresher = {
  readonly refresh: (keys: readonly QueryKey[], rest?: number) => void;
  readonly refreshAll: () => void;
  readonly startAgain: () => void;
};

export function isInView(): boolean {
  return Platform.OS !== 'web' || focusManager.isFocused();
}

export async function letRunningFetchesFinish(queryClient: QueryClient, queryKey: QueryKey) {
  const running = () =>
    queryClient
      .getQueryCache()
      .findAll({ queryKey, fetchStatus: 'fetching' })
      .flatMap((query) => query.promise ?? []);
  for (let fetches = running(); fetches.length > 0; fetches = running()) {
    await Promise.allSettled(fetches);
  }
}

export function createQueryRefresher(queryClient: QueryClient, turns: Turns): QueryRefresher {
  const invalidate = (filters: InvalidateQueryFilters) =>
    queryClient.invalidateQueries({ ...filters, refetchType: isInView() ? 'active' : 'none' });

  function refresh(keys: readonly QueryKey[], rest?: number) {
    for (const queryKey of keys) {
      if (!isInView()) {
        void invalidate({ queryKey });
        continue;
      }
      if (!queryClient.getQueryCache().find({ queryKey, exact: false })) continue;
      turns.take(hashKey(queryKey), {
        before: () => letRunningFetchesFinish(queryClient, queryKey),
        work: () => invalidate({ queryKey }),
        ...(rest === undefined ? {} : { rest }),
      });
    }
  }

  return {
    refresh,
    refreshAll: () => {
      const queries = queryClient.getQueryCache().getAll();
      const told = queries.filter(({ meta }) => meta?.['hasNoEvents'] !== true);
      refresh(told.map(({ queryKey }) => queryKey));
    },
    startAgain: () => void invalidate({}),
  };
}
