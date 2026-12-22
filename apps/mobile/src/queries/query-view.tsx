import type { UseQueryResult } from '@tanstack/react-query';
import { ErrorState, LoadingState, OfflineState, StaleNotice } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import { isUnreachable } from '@/hub/failure';
import { useOffline } from '@/hub/use-offline';

import { useProblem } from './use-problem';

export type QueryState<Data> = Pick<UseQueryResult<Data>, 'data' | 'error'> & {
  readonly refetch: () => Promise<unknown>;
};

type QueryViewProps<Data> = {
  readonly query: QueryState<Data>;
  readonly loading: string;
  readonly failed: string;
  readonly children: (data: Data) => ReactNode;
};

export function QueryView<Data>({ query, loading, failed, children }: QueryViewProps<Data>) {
  const { data, error, refetch } = query;
  const offline = useOffline();
  const problem = useProblem(error);
  const retry = () => void refetch();

  if (data !== undefined) {
    return (
      <>
        {problem ? (
          <StaleNotice message={`${problem} Showing saved data.`} onRetry={retry} />
        ) : null}
        {children(data)}
      </>
    );
  }
  if (offline || isUnreachable(error)) {
    return (
      <OfflineState
        title={offline ? 'You are offline' : 'The hub cannot be reached'}
        message="Check that this device is connected to your tailnet and that the hub is running."
        onRetry={retry}
      />
    );
  }
  if (problem) return <ErrorState title={failed} message={problem} onRetry={retry} />;
  return <LoadingState message={loading} />;
}
