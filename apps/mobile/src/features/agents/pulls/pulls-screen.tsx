import type { AgentOpenPullRequest, AgentPullRequestList } from '@tsynapse/api';
import { ArrowLeft, ExternalLink, GitPullRequest } from '@tamagui/lucide-icons';
import { Button, EmptyState, IconButton, Row } from '@tsynapse/ui';
import { useIsFocused, useLocalSearchParams } from 'expo-router';
import { Text, View, XStack, YStack } from 'tamagui';

import { WakeOffer } from '@/features/files/wake-offer';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { useHasDetails } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { withRows } from '@/queries/with-data';
import { useNow } from '@/time/use-now';

import { openProject } from '../open-agent';
import { useProject } from '../projects/project-queries';
import { pullRequestProblem } from '../publish/branch-words';
import { GitHubHelp } from '../publish/git-hub-help';
import { askToOpen } from '../text/answer/ask-to-open';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';

import { useOpenPulls } from './pull-queries';
import { obstacleTold, openText, pullDetail } from './pull-words';

type PullRowProps = { readonly pull: AgentOpenPullRequest; readonly now: number };

function PullRow({ pull, now }: PullRowProps) {
  const { number, title, url } = pull;
  return (
    <Row
      icon={GitPullRequest}
      title={`#${number} ${revealHidden(title)}`}
      titleLines={2}
      problem={pullRequestProblem(pull)}
      detail={pullDetail(pull, now)}
      trailing={<ExternalLink size="$icon.standard" color="$textFaint" />}
      onPress={() => void askToOpen(url)}
    />
  );
}

type ObstacleProps = {
  readonly projectId: string;
  readonly list: AgentPullRequestList & {
    readonly obstacle: NonNullable<AgentPullRequestList['obstacle']>;
  };
  readonly look: () => Promise<unknown>;
};

function Obstacle({ projectId, list: { obstacle, nodeId = '' }, look }: ObstacleProps) {
  const { refreshing, refresh } = useManualRefresh(look);
  const { data: project } = useProject(projectId);
  const { get, nameOf } = useComputers();
  const { title, message = '', help } = obstacleTold(obstacle, nameOf(nodeId));
  const away = project?.computers[0]?.nodeId;
  return (
    <EmptyState title={title} message={message}>
      {help ? <GitHubHelp help={help} nodeId={nodeId} /> : null}
      {obstacle === 'no_computer' && away ? (
        <WakeOffer computer={get(away)} inGap="$4" then="Then the pull requests show up here." />
      ) : null}
      <Button look="outline" busy={refreshing} onPress={refresh}>
        Look again
      </Button>
    </EmptyState>
  );
}

function Head({ projectId }: { readonly projectId: string }) {
  const isBeside = useHasDetails();
  if (!isBeside) return <PageTitle>Pull requests</PageTitle>;
  return (
    <XStack items="center">
      <IconButton
        label="Back to the project"
        icon={ArrowLeft}
        onPress={() => openProject(projectId)}
      />
      <View flex={1}>
        <PageTitle>Pull requests</PageTitle>
      </View>
    </XStack>
  );
}

function About({ list }: { readonly list: AgentPullRequestList }) {
  const { nameOf } = useComputers();
  return (
    <YStack pb="$3" px="$1">
      <Text fontSize="$2" color="$textMuted">
        {`${openText(list)}. Asked through ${nameOf(list.nodeId ?? '')}.`}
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
      <Head projectId={projectId} />
      {data && obstacle ? (
        <Obstacle projectId={projectId} list={{ ...data, obstacle }} look={query.refetch} />
      ) : (
        <GroupedList
          query={withRows(query, data?.items)}
          loading="Asking GitHub…"
          failed="Could not load the pull requests"
          empty={{
            title: 'No open pull request',
            message: 'When an agent or a person opens one, it is here.',
          }}
          {...(data && data.total > 0 ? { header: <About list={data} /> } : {})}
          keyOf={({ number }) => String(number)}
          renderItem={(pull) => <PullRow pull={pull} now={now} />}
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
