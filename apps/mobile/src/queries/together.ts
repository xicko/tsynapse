import type { QueryState } from './query-view';

type Queries = Readonly<Record<string, QueryState<unknown>>>;

type DataOf<Asked extends Queries> = {
  readonly [Name in keyof Asked]: Exclude<Asked[Name]['data'], undefined>;
};

export function together<Asked extends Queries>(asked: Asked): QueryState<DataOf<Asked>> {
  const queries = Object.values(asked);
  const isThere = queries.every(({ data }) => data !== undefined);
  const data = Object.fromEntries(Object.entries(asked).map(([name, query]) => [name, query.data]));
  return {
    data: isThere ? (data as DataOf<Asked>) : undefined,
    error: queries.find(({ error }) => error)?.error ?? null,
    dataUpdatedAt: Math.min(...queries.map(({ dataUpdatedAt = 0 }) => dataUpdatedAt)),
    refetch: () => Promise.all(queries.map(({ refetch }) => refetch())),
  };
}
