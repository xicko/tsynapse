import type { AgentOpenPullRequest, AgentPullRequestList } from '@tsynapse/api';
import { GitPullRequest } from '@tamagui/lucide-icons';
import { Row, Text } from '@tsynapse/ui';
import { useIsFocused, useLocalSearchParams } from 'expo-router';
import { View, YStack } from 'tamagui';

import { BesideList } from '@/navigation/details/beside-list';
import { GroupedList } from '@/queries/grouped-list';
import { withRows } from '@/queries/with-data';
import { useNow } from '@/time/use-now';

import { openProject, openPull } from '../open-agent';
import { pullRequestProblem } from '../publish/branch-words';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';

import { useOpenPulls } from './pull-queries';
import { openText, pullDetail } from './pull-words';
import { PullsHead } from './pulls-head';
import { PullsObstacle } from './pulls-obstacle';
import { useTimeOfOld } from './read-before';
import { PullsShape } from './pulls-shape';

type PullRowProps = {
  readonly projectId: string;
  readonly pull: AgentOpenPullRequest;
  readonly now: number;
};

function PullRow({ projectId, pull, now }: PullRowProps) {
  const { number, title } = pull;
  return (
    <Row
      icon={GitPullRequest}
      title={`#${number} ${revealHidden(title)}`}
      titleLines={2}
      problem={pullRequestProblem(pull)}
      detail={pullDetail(pull, now)}
      onPress={() => openPull(projectId, number)}
    />
  );
}

type AboutProps = {
  readonly list: AgentPullRequestList;
  readonly updatedAt: number;
  readonly looking: boolean;
};

function About({ list, updatedAt, looking }: AboutProps) {
  const { nameOf } = useComputers();
  const old = useTimeOfOld(updatedAt);
  const computer = nameOf(list.nodeId ?? '');
  return (
    <YStack pb="$3" px="$1">
      <Text fontSize="$2" color="$textMuted">
        {`${[openText(list), old].filter(Boolean).join(' ')}. ${old && looking ? `Asking ${computer} again…` : `Asked through ${computer}.`}`}
      </Text>
    </YStack>
  );
}

export function PullsPage({ projectId }: { readonly projectId: string }) {
  const now = useNow();
  const query = useOpenPulls(projectId, { follows: useIsFocused() });
  const { data } = query;
  const { obstacle } = data ?? {};
  return (
    <View key={projectId} flex={1} bg="$background">
      <PullsHead
        title="Pull requests"
        back="Back to the project"
        onBack={() => openProject(projectId)}
      />
      {data && obstacle ? (
        <PullsObstacle
          projectId={projectId}
          obstacle={obstacle}
          nodeId={data.nodeId}
          look={query.refetch}
        />
      ) : (
        <GroupedList
          query={withRows(query, data?.items)}
          loading="Asking GitHub…"
          shape={<PullsShape />}
          failed="Could not load the pull requests"
          empty={{
            title: 'No open pull request',
            message: 'When an agent or a person opens one, it is here.',
          }}
          {...(data && data.total > 0
            ? {
                header: (
                  <About list={data} updatedAt={query.dataUpdatedAt} looking={query.isFetching} />
                ),
              }
            : {})}
          keyOf={({ number }) => String(number)}
          renderItem={(pull) => <PullRow projectId={projectId} pull={pull} now={now} />}
        />
      )}
    </View>
  );
}

export function PullsScreen() {
  const { projectId } = useLocalSearchParams<{ projectId: string }>();
  return (
    <BesideList list="/agents" itemId={projectId} as="pulls">
      <PullsPage projectId={projectId} />
    </BesideList>
  );
}
