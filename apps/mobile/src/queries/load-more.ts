import type { UseInfiniteQueryResult } from '@tanstack/react-query';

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

export async function loadMore(query: LoadableQuery): Promise<void> {
  if (!query.hasNextPage) return;
  let state: FetchState = query;
  while (state.fetchStatus === 'fetching') state = await query.refetch(joinRunningFetch);
  await query.fetchNextPage?.(joinRunningFetch);
}
