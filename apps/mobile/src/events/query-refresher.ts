import { hashKey, type QueryClient, type QueryKey } from '@tanstack/react-query';

export type QueryRefresher = {
  readonly refresh: (keys: readonly QueryKey[]) => void;
  readonly refreshAll: () => void;
};

async function letRunningFetchesFinish(queryClient: QueryClient, queryKey: QueryKey) {
  const running = () =>
    queryClient
      .getQueryCache()
      .findAll({ queryKey, fetchStatus: 'fetching' })
      .flatMap((query) => query.promise ?? []);
  for (let fetches = running(); fetches.length > 0; fetches = running()) {
    await Promise.allSettled(fetches);
  }
}

export function createQueryRefresher(queryClient: QueryClient): QueryRefresher {
  const running = new Map<string, { again: boolean }>();

  async function run(queryKey: QueryKey, hash: string) {
    const turn = { again: true };
    running.set(hash, turn);
    while (turn.again) {
      await letRunningFetchesFinish(queryClient, queryKey);
      turn.again = false;
      await queryClient.invalidateQueries({ queryKey });
    }
    running.delete(hash);
  }

  function refresh(keys: readonly QueryKey[]) {
    for (const queryKey of keys) {
      const hash = hashKey(queryKey);
      const turn = running.get(hash);
      if (turn) turn.again = true;
      else void run(queryKey, hash);
    }
  }

  return {
    refresh,
    refreshAll: () => {
      const queries = queryClient.getQueryCache().getAll();
      refresh(queries.map(({ queryKey }) => queryKey));
    },
  };
}
