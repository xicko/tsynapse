import { t } from '@lingui/core/macro';
import type { AgentOpenPullRequest, AgentPullRequestList } from '@tsynapse/api';
import { Row, Text } from '@tsynapse/ui';
import { useIsFocused, useLocalSearchParams } from 'expo-router';
import { View, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { BesideList } from '@/navigation/details/beside-list';
import { GroupedList } from '@/queries/grouped-list';
import { withRows } from '@/queries/with-data';
import { useNow } from '@/time/use-now';

import { openProject, openPull } from '../open-agent';
import { pullRequestProblem } from '../publish/branch-words';
import { useComputers } from '../use-computers';

import { useOpenPulls } from './pull-queries';
import { openText, pullDetail } from './pull-words';
import { PullsHead } from './pulls-head';
import { PullsObstacle } from './pulls-obstacle';
import { useAge } from './read-before';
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
      icon="pullRequest"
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
  readonly query: ReturnType<typeof useOpenPulls>;
};

function About({ list, query }: AboutProps) {
  const { nameOf } = useComputers();
  const { old, looking } = useAge(query);
  const computer = nameOf(list.nodeId ?? '');
  const open = openText(list);
  const said = old ? t`${open} ${old}.` : `${open}.`;
  const asked = old && looking ? t`Asking ${computer} again…` : t`Asked through ${computer}.`;
  return (
    <YStack pb="$3" px="$1">
      <Text fontSize="$2" color="$textMuted">
        {[said, asked].join(' ')}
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
        title={t`Pull requests`}
        back={t`Back to the project`}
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
          loading={t`Asking GitHub…`}
          shape={<PullsShape />}
          failed={t`Could not load the pull requests`}
          empty={{
            title: t`No open pull request`,
            message: t`When an agent or a person opens one, it is here.`,
          }}
          {...(data && data.total > 0
            ? {
                header: <About list={data} query={query} />,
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
