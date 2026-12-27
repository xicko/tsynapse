import type { LoadableQuery } from './load-more';
import type { QueryState } from './query-view';

export type ListState<Item> = QueryState<readonly Item[]> &
  LoadableQuery & { readonly isFetchNextPageError?: boolean };

export function withData<Data>(
  { error, dataUpdatedAt, refetch }: QueryState<unknown>,
  data: Data | undefined,
): QueryState<Data> {
  return { data, error, dataUpdatedAt, refetch };
}

export function withRows<Row>(
  query: Omit<ListState<unknown>, 'data'>,
  rows: readonly Row[] | undefined,
): ListState<Row> {
  const { error, dataUpdatedAt, refetch } = query;
  const { fetchStatus, hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } =
    query;
  return {
    data: rows,
    error,
    dataUpdatedAt,
    refetch,
    fetchStatus,
    hasNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
    fetchNextPage,
  };
}
