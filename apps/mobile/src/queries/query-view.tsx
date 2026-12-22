import type { UseQueryResult } from '@tanstack/react-query';
import { ErrorState, LoadingState, OfflineState, StaleNotice } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import { failureMessage, isUnreachable } from '@/hub/failure';

export type QueryState<Data> = Pick<
  UseQueryResult<Data>,
  'data' | 'error' | 'fetchStatus' | 'refetch'
>;

type QueryViewProps<Data> = {
  readonly query: QueryState<Data>;
  readonly loading: string;
  readonly failed: string;
  readonly children: (data: Data) => ReactNode;
};

const offlineMessage = 'This device is offline.';

export function QueryView<Data>({ query, loading, failed, children }: QueryViewProps<Data>) {
  const { data, error, fetchStatus, refetch } = query;
  const offline = fetchStatus === 'paused';
  const retry = () => void refetch();

  if (data !== undefined) {
    const problem = offline ? offlineMessage : error ? failureMessage(error) : undefined;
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
  if (error) return <ErrorState title={failed} message={failureMessage(error)} onRetry={retry} />;
  return <LoadingState message={loading} />;
}
