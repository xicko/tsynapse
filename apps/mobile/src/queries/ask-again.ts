import { useIsFetching, useQueryClient, type Query } from '@tanstack/react-query';

const firstLoads = {
  type: 'active',
  predicate: ({ state }: Query) => state.data === undefined && state.fetchStatus === 'fetching',
} as const;

export function useAskAgain(): (() => void) | undefined {
  const queryClient = useQueryClient();
  if (useIsFetching(firstLoads) === 0) return undefined;
  return () => {
    const waiting = new Set(queryClient.getQueryCache().findAll(firstLoads));
    const those = { predicate: (query: Query) => waiting.has(query) };
    void queryClient.cancelQueries(those).then(() => queryClient.refetchQueries(those));
  };
}
