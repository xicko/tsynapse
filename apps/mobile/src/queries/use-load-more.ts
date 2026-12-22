import type { UseInfiniteQueryResult } from '@tanstack/react-query';
import { useRef } from 'react';

type FetchOptions = { readonly cancelRefetch: boolean };
type FetchState = Pick<UseInfiniteQueryResult, 'fetchStatus'>;

export type Paging = {
  readonly hasNextPage?: boolean;
  readonly isFetchingNextPage?: boolean;
  readonly isFetchNextPageError?: boolean;
  readonly fetchNextPage?: (options?: FetchOptions) => Promise<unknown>;
};

type LoadableQuery = Paging &
  FetchState & { readonly refetch: (options?: FetchOptions) => Promise<FetchState> };

const joinRunningFetch = { cancelRefetch: false };

async function fetchNext(query: LoadableQuery) {
  let state: FetchState = query;
  while (state.fetchStatus === 'fetching') state = await query.refetch(joinRunningFetch);
  await query.fetchNextPage?.(joinRunningFetch);
}

export function useLoadMore(query: LoadableQuery): () => void {
  const running = useRef(false);
  return () => {
    if (!query.hasNextPage || running.current) return;
    running.current = true;
    void fetchNext(query).finally(() => {
      running.current = false;
    });
  };
}
