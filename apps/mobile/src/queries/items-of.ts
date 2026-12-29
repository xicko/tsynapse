import { useTellMissing } from './missing-parts';

type Part<Item> = Omit<Parameters<typeof useTellMissing>[0], 'data' | 'holdsPage'> & {
  readonly data: readonly Item[] | undefined;
};

const nothing: readonly never[] = [];

export function useItemsOf<Item>(query: Part<Item>, what: string): readonly Item[] {
  const { data, error, refetch, isLoading } = query;
  useTellMissing({ data, error, refetch, isLoading, holdsPage: false }, what);
  return data ?? nothing;
}
