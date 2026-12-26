import type { UseQueryResult } from '@tanstack/react-query';
import { ErrorState, FadeIn, LoadingState, Reveal, SmoothHeight, StaleNotice } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { getTokenValue } from 'tamagui';

import { useHubMissing } from '@/events/connection-watch';
import { HubAway } from '@/events/hub-away';
import { useTellAge } from '@/events/shown-age';
import { useReach } from '@/events/use-reach';
import { isUnreachable } from '@/hub/failure';
import { useOffline } from '@/hub/use-offline';

import { useSaysItself } from './missing-parts';
import { useProblem } from './use-problem';

export type QueryState<Data> = Pick<UseQueryResult<Data>, 'data' | 'error'> & {
  readonly dataUpdatedAt?: number;
  readonly refetch: () => Promise<unknown>;
};

type QueryViewProps<Data> = {
  readonly query: QueryState<Data>;
  readonly loading: string;
  readonly failed: string;
  readonly fits?: 'page' | 'content';
  readonly children: (data: Data) => ReactNode;
};

const frames = {
  page: () => ({ flex: 1, minHeight: 0 }),
  content: () => ({ flexShrink: 1, minHeight: 0, gap: Number(getTokenValue('$4', 'space')) }),
} as const;

export function SavedDataNotes<Data>({ query }: Pick<QueryViewProps<Data>, 'query'>) {
  const { error, dataUpdatedAt, refetch } = query;
  const missing = useHubMissing();
  const offline = useOffline();
  const problem = useProblem(error);
  const away = offline || isUnreachable(error);
  useTellAge(dataUpdatedAt);
  return (
    <Reveal open={problem !== undefined && !(missing && away)}>
      <StaleNotice message={`${problem} Showing saved data.`} onRetry={() => void refetch()} />
    </Reveal>
  );
}

function QueryStates<Data>({
  query,
  loading,
  failed,
  fits = 'page',
  children,
}: QueryViewProps<Data>) {
  const { data, error, refetch } = query;
  const [wasThere] = useState(data !== undefined);
  const reach = useReach();
  const offline = useOffline();
  const problem = useProblem(error);
  const away = offline || isUnreachable(error);
  const retry = () => void refetch();
  const isAway = away || reach !== 'ok';
  useSaysItself(fits === 'page' && data === undefined && (isAway || problem !== undefined));

  if (data !== undefined) {
    return (
      <>
        <SavedDataNotes query={query} />
        <FadeIn still={wasThere} style={frames[fits]()}>
          {children(data)}
        </FadeIn>
      </>
    );
  }
  if (isAway) return <HubAway reach={reach} onRetry={retry} />;
  if (problem) return <ErrorState title={failed} message={problem} onRetry={retry} />;
  return <LoadingState message={loading} />;
}

export function QueryView<Data>(props: QueryViewProps<Data>) {
  const states = <QueryStates {...props} />;
  return props.fits === 'content' ? <SmoothHeight>{states}</SmoothHeight> : states;
}
