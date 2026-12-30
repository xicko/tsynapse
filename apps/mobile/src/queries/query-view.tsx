import { t } from '@lingui/core/macro';
import type { UseQueryResult } from '@tanstack/react-query';
import { ErrorState, FadeIn, Reveal, SmoothHeight, StaleNotice } from '@tsynapse/ui';
import { useState, type ReactElement, type ReactNode } from 'react';
import { ScrollView } from 'react-native';
import { getTokenValue } from 'tamagui';

import { useHubMissing } from '@/events/connection-watch';
import { HubAway } from '@/events/hub-away';
import { useTellAge } from '@/events/shown-age';
import { useReach } from '@/events/use-reach';
import { isRefused, isUnreachable } from '@/hub/failure';
import { isGone } from '@/hub/is-missing';
import { useOffline } from '@/hub/use-offline';
import { sentence } from '@/sentences/sentence';

import { ArrivesTogether } from './arrives-together';
import { useTellSeen, useTellWaiting } from './missing-parts';
import { useErrorUntilAskedAgain } from './use-lasting-error';
import { useProblem } from './use-problem';
import { WaitingState } from './waiting-state';

export type QueryState<Data> = Pick<UseQueryResult<Data>, 'data' | 'error'> & {
  readonly errorUpdateCount?: number;
  readonly dataUpdatedAt: number;
  readonly refetch: () => Promise<unknown>;
};

type QueryViewProps<Data> = {
  readonly query: QueryState<Data>;
  readonly loading: string;
  readonly shape?: ReactElement | undefined;
  readonly failed: string;
  readonly gone?: {
    readonly title: string;
    readonly message: string;
    readonly children?: ReactNode;
  };
  readonly fits?: 'page' | 'content';
  readonly children: (data: Data) => ReactNode;
};

const contentFrame = () => ({
  flexShrink: 1,
  minHeight: 0,
  gap: Number(getTokenValue('$4', 'space')),
});

type SavedDataNotesProps<Data> = Pick<QueryViewProps<Data>, 'query'> & {
  readonly inGap?: '$2' | '$5';
  readonly appears?: boolean;
};

export function SavedDataNotes<Data>({ query, inGap, appears = false }: SavedDataNotesProps<Data>) {
  const { data, error, dataUpdatedAt, refetch } = query;
  const missing = useHubMissing();
  const offline = useOffline();
  const problem = useProblem(error);
  const said = sentence(problem ?? '');
  const away = offline || isUnreachable(error);
  useTellAge(dataUpdatedAt);
  useTellWaiting(data === undefined && problem === undefined);
  return (
    <Reveal open={problem !== undefined && !(missing && away)} inGap={inGap} appears={appears}>
      <StaleNotice
        message={data === undefined ? said : t`${said} Showing saved data.`}
        onRetry={isRefused(error) ? undefined : () => void refetch()}
      />
    </Reveal>
  );
}

const wholePage = { flexGrow: 1 } as const;

type StateInItsPlaceProps = Required<Pick<QueryViewProps<unknown>, 'fits'>> & {
  readonly children: ReactElement;
};

function StateInItsPlace({ fits, children }: StateInItsPlaceProps) {
  if (fits === 'content') return children;
  return (
    <ScrollView
      alwaysBounceVertical={false}
      keyboardShouldPersistTaps="handled"
      contentContainerStyle={wholePage}
    >
      {children}
    </ScrollView>
  );
}

function QueryStates<Data>({
  query,
  loading,
  shape,
  failed,
  gone,
  fits = 'page',
  children,
}: QueryViewProps<Data>) {
  const { data } = query;
  const { error, askAgain } = useErrorUntilAskedAgain(query);
  const [wasThere] = useState(data !== undefined);
  const reach = useReach();
  const offline = useOffline();
  const problem = useProblem(error);
  const away = offline || isUnreachable(error);
  const isAway = away || reach !== 'ok';
  useTellSeen(fits === 'page' && data === undefined && problem !== undefined);

  const inItsPlace = (state: ReactElement) => (
    <StateInItsPlace fits={fits}>{state}</StateInItsPlace>
  );

  if (gone && isGone(error)) return inItsPlace(<ErrorState {...gone} />);
  if (data === undefined && problem && isRefused(error)) {
    return inItsPlace(<ErrorState title={t`Not allowed`} message={sentence(problem)} />);
  }
  if (data === undefined && isAway)
    return inItsPlace(<HubAway isPage={fits === 'page'} reach={reach} onRetry={askAgain} />);
  if (data === undefined && problem) {
    return inItsPlace(<ErrorState title={failed} message={problem} onRetry={askAgain} />);
  }
  const loaded =
    data === undefined ? undefined : (
      <>
        <SavedDataNotes query={query} />
        {children(data)}
      </>
    );
  if (fits === 'page') {
    return (
      <ArrivesTogether loading={loading} shape={shape} still={wasThere}>
        {loaded}
      </ArrivesTogether>
    );
  }
  if (loaded === undefined) return <WaitingState message={loading} shape={shape} />;
  return (
    <FadeIn still={wasThere} style={contentFrame()}>
      {loaded}
    </FadeIn>
  );
}

export function QueryView<Data>(props: QueryViewProps<Data>) {
  const states = <QueryStates {...props} />;
  return props.fits === 'content' ? <SmoothHeight>{states}</SmoothHeight> : states;
}
