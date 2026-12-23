import type { UseQueryResult } from '@tanstack/react-query';
import { ErrorState, LoadingState, StaleNotice } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import { useHubMissing } from '@/events/connection-watch';
import { HubAway } from '@/events/hub-away';
import { useReach } from '@/events/use-reach';
import { isUnreachable } from '@/hub/failure';
import { useOffline } from '@/hub/use-offline';

import { AgeLine } from './age-line';
import { useProblem } from './use-problem';

export type QueryState<Data> = Pick<UseQueryResult<Data>, 'data' | 'error'> & {
  readonly dataUpdatedAt?: number;
  readonly refetch: () => Promise<unknown>;
};

type QueryViewProps<Data> = {
  readonly query: QueryState<Data>;
  readonly loading: string;
  readonly failed: string;
  readonly children: (data: Data) => ReactNode;
};

export function QueryView<Data>({ query, loading, failed, children }: QueryViewProps<Data>) {
  const { data, error, dataUpdatedAt, refetch } = query;
  const missing = useHubMissing();
  const reach = useReach();
  const offline = useOffline();
  const problem = useProblem(error);
  const away = offline || isUnreachable(error);
  const retry = () => void refetch();

  if (data !== undefined) {
    return (
      <>
        {dataUpdatedAt ? <AgeLine updatedAt={dataUpdatedAt} /> : null}
        {problem && !(missing && away) ? (
          <StaleNotice message={`${problem} Showing saved data.`} onRetry={retry} />
        ) : null}
        {children(data)}
      </>
    );
  }
  if (away || reach !== 'ok') return <HubAway reach={reach} onRetry={retry} />;
  if (problem) return <ErrorState title={failed} message={problem} onRetry={retry} />;
  return <LoadingState message={loading} />;
}
