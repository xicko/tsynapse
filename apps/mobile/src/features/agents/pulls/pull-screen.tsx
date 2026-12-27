import type { AgentPullRequestFile, AgentWholePullRequest } from '@tsynapse/api';
import { Bot, ExternalLink } from '@tamagui/lucide-icons';
import { Button, EmptyState, Problem } from '@tsynapse/ui';
import { router, useIsFocused, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { isMissing } from '@/hub/is-missing';
import { BesideList } from '@/navigation/details/beside-list';
import { ListFooter } from '@/queries/query-list';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { startOnPullHref } from '../agent-routes';
import { filesText } from '../changes/counts';
import { openPulls } from '../open-agent';
import { pullRequestProblem } from '../publish/branch-words';
import { LineCounts } from '../sessions/steps/diff-view';
import { askToOpen } from '../text/answer/ask-to-open';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';

import { MarkedBody } from './marked-body';
import { PullFile } from './pull-file';
import { PullChecks, PullComments, PullCommits } from './pull-parts';
import { usePull, usePullFiles } from './pull-queries';
import { standingText } from './pull-words';
import { PullsHead } from './pulls-head';
import { PullsObstacle } from './pulls-obstacle';

const none: ReadonlySet<string> = new Set();
const noFiles: readonly AgentPullRequestFile[] = [];

type PullPlace = { readonly projectId: string; readonly number: number };

type SummaryProps = { readonly pull: AgentWholePullRequest; readonly projectId: string };

function Summary({ pull, projectId }: SummaryProps) {
  const now = useNow();
  const { number, title, url, state, author, branch, base, fork, changedAt } = pull;
  const problem = pullRequestProblem(pull);
  const standing = standingText(pull);
  return (
    <YStack gap="$1">
      <Text role="heading" fontSize="$5" fontWeight="600">
        {revealHidden(title)}
      </Text>
      {problem ? <Problem lasts>{problem}</Problem> : null}
      {standing ? <Text fontSize="$3">{standing}</Text> : null}
      <Text fontSize="$2" color="$textMuted">
        {`${revealHidden(author ?? 'A deleted account')} · ${shortTime(changedAt, now)}`}
      </Text>
      <PlainText code fontSize="$2" color="$textMuted">
        {`${fork ? 'a copy: ' : ''}${branch} → ${base}`}
      </PlainText>
      <XStack mt="$2" gap="$2" flexWrap="wrap">
        {state === 'open' ? (
          <Button
            look="outline"
            icon={Bot}
            onPress={() => router.push(startOnPullHref(projectId, number))}
          >
            Work on this
          </Button>
        ) : null}
        <Button look="outline" icon={ExternalLink} onPress={() => void askToOpen(url)}>
          Open on GitHub
        </Button>
      </XStack>
    </YStack>
  );
}

function FilesHead({ pull }: { readonly pull: AgentWholePullRequest }) {
  return (
    <XStack items="center" gap="$2" px="$1">
      <Text role="heading" flex={1} fontSize="$2" fontWeight="600" color="$textMuted">
        {`${filesText(pull.files)} changed`}
      </Text>
      <LineCounts added={pull.added} removed={pull.removed} />
    </XStack>
  );
}

function Head({ pull, projectId }: SummaryProps) {
  return (
    <YStack gap="$5" pb="$2">
      <Summary pull={pull} projectId={projectId} />
      {pull.body ? <MarkedBody>{pull.body}</MarkedBody> : null}
      <PullChecks runs={pull.runs} />
      <PullCommits {...pull} />
      <PullComments {...pull} />
      <FilesHead pull={pull} />
    </YStack>
  );
}

type LoadedPullProps = PullPlace & {
  readonly pull: AgentWholePullRequest;
  readonly look: () => Promise<unknown>;
};

function LoadedPull({ projectId, number, pull, look }: LoadedPullProps) {
  const files = usePullFiles({ projectId, number }, pull.files > 0 ? pull.head : undefined);
  const { refreshing, refresh } = useManualRefresh(look);
  const [open, setOpen] = useState(none);
  const toggle = (path: string) =>
    setOpen((before) => {
      const next = new Set(before);
      if (!next.delete(path)) next.add(path);
      return next;
    });
  const shown = files.data ?? noFiles;
  const unlisted = files.data ? pull.files - shown.length : 0;
  return (
    <FlatList
      testID="pull"
      data={shown}
      extraData={open}
      keyExtractor={({ path }) => path}
      renderItem={({ item }) => (
        <PullFile
          id={`pulls/${projectId}/${number}/${pull.head}`}
          file={item}
          open={open.has(item.path)}
          onToggle={toggle}
        />
      )}
      contentContainerStyle={{
        ...columnStyle('text'),
        paddingTop: pageEdge,
        paddingBottom: spaceBelow,
      }}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
      ListHeaderComponent={<Head pull={pull} projectId={projectId} />}
      ListFooterComponent={
        unlisted > 0 ? (
          <Text pt="$3" fontSize="$2" color="$textMuted">
            {`${filesText(unlisted)} more changed, which are only on GitHub.`}
          </Text>
        ) : (
          <ListFooter
            loading={files.isLoading}
            failed={files.isError}
            onRetry={() => void files.refetch()}
          />
        )
      }
    />
  );
}

export function PullPage({ projectId, number }: PullPlace) {
  const query = usePull({ projectId, number }, { follows: useIsFocused() });
  const { data } = query;
  return (
    <View key={`${projectId} ${number}`} flex={1} bg="$background">
      <PullsHead
        title={`Pull request #${number}`}
        back="Back to the pull requests"
        onBack={() => openPulls(projectId)}
      />
      {isMissing(query.error) ? (
        <EmptyState
          title="There is no such pull request"
          message="The number may belong to an issue, or the project is gone."
        />
      ) : data?.obstacle ? (
        <PullsObstacle
          projectId={projectId}
          obstacle={data.obstacle}
          nodeId={data.nodeId}
          look={query.refetch}
        />
      ) : (
        <QueryView query={query} loading="Asking GitHub…" failed="Could not load the pull request">
          {({ pullRequest }) =>
            pullRequest ? (
              <LoadedPull
                projectId={projectId}
                number={number}
                pull={pullRequest}
                look={query.refetch}
              />
            ) : null
          }
        </QueryView>
      )}
    </View>
  );
}

export function PullScreen() {
  const { projectId, number } = useLocalSearchParams<{ projectId: string; number: string }>();
  return (
    <BesideList list="/agents" itemId={`${projectId}/${number}`} as="pull">
      <PullPage projectId={projectId} number={Number(number)} />
    </BesideList>
  );
}
