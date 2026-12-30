import type { LoadableQuery } from './load-more';
import type { QueryState } from './query-view';

export type ListState<Item> = QueryState<readonly Item[]> &
  LoadableQuery & { readonly isFetchNextPageError?: boolean };

export function withData<Data>(
  { error, errorUpdateCount = 0, dataUpdatedAt, refetch }: QueryState<unknown>,
  data: Data | undefined,
): QueryState<Data> {
  return { data, error, errorUpdateCount, dataUpdatedAt, refetch };
}

export function withRows<Row>(
  query: Omit<ListState<unknown>, 'data'>,
  rows: readonly Row[] | undefined,
): ListState<Row> {
  const { error, errorUpdateCount = 0, dataUpdatedAt, refetch } = query;
  const { fetchStatus, hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } =
    query;
  return {
    data: rows,
    error,
    errorUpdateCount,
    dataUpdatedAt,
    refetch,
    fetchStatus,
    hasNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
    fetchNextPage,
  };
}
