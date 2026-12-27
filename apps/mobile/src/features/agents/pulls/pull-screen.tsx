import { plural, t } from '@lingui/core/macro';
import type { AgentPullRequestFile } from '@tsynapse/api';
import { Bot, ExternalLink } from '@tamagui/lucide-icons';
import { Button, EmptyState, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { router, useIsFocused, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { isMissing } from '@/hub/is-missing';
import { BesideList } from '@/navigation/details/beside-list';
import { QueryView, SavedDataNotes } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { startOnPullHref } from '../agent-routes';
import { openPulls } from '../open-agent';
import { LineCounts } from '../sessions/steps/diff-view';
import { askToOpen } from '../text/answer/ask-to-open';

import { MarkedBody } from './marked-body';
import { MergeButton } from './merge-button';
import { isMergeOffered, whatHoldsBack } from './merge-words';
import type { LoadedPullRequest, PullPlace } from './pull-changes';
import { PullFile } from './pull-file';
import { PullChecks, PullComments, PullCommits } from './pull-parts';
import { PullLines } from './pull-lines';
import { PullSwitches } from './pull-switches';
import { useOpenPulls, usePull, usePullFiles } from './pull-queries';
import { PullsHead } from './pulls-head';
import { PullsObstacle } from './pulls-obstacle';
import { PullShape } from './pulls-shape';
import { useAge, type Age } from './read-before';

const none: ReadonlySet<string> = new Set();
const noFiles: readonly AgentPullRequestFile[] = [];

type PageProps = { readonly projectId: string; readonly number: number };

type SummaryProps = {
  readonly pull: LoadedPullRequest;
  readonly place: PullPlace;
  readonly age: Age;
};

function Summary({ pull, place, age }: SummaryProps) {
  const { number, url, state } = pull;
  const isOn = pull.mergeWhenReady?.on ?? false;
  const held = isMergeOffered(pull) && !isOn ? whatHoldsBack(pull) : undefined;
  return (
    <YStack gap="$1">
      <PullLines pull={pull} {...age} />
      <XStack mt="$2" gap="$2" flexWrap="wrap">
        {state === 'open' ? (
          <Button
            look="outline"
            icon={Bot}
            onPress={() => router.push(startOnPullHref(place.projectId, number))}
          >
            {t`Work on this`}
          </Button>
        ) : null}
        <MergeButton place={place} pull={pull} old={age.old !== undefined} />
        <Button look="outline" icon={ExternalLink} onPress={() => void askToOpen(url)}>
          {t`Open on GitHub`}
        </Button>
      </XStack>
      {held ? (
        <Text pt="$1" fontSize="$2" color="$textMuted">
          {held}
        </Text>
      ) : null}
    </YStack>
  );
}

function FilesHead({ pull }: Pick<SummaryProps, 'pull'>) {
  return (
    <XStack items="center" gap="$2" px="$1">
      <Text role="heading" flex={1} fontSize="$2" fontWeight="600" color="$textMuted">
        {plural(pull.files, { one: '# file changed', other: '# files changed' })}
      </Text>
      <LineCounts added={pull.added} removed={pull.removed} />
    </XStack>
  );
}

function Head({ pull, place, age }: SummaryProps) {
  return (
    <YStack gap="$5" pb="$2">
      <Summary pull={pull} place={place} age={age} />
      <PullSwitches place={place} pull={pull} old={age.old !== undefined} />
      {pull.body ? <MarkedBody>{pull.body}</MarkedBody> : null}
      <PullChecks runs={pull.runs} />
      <PullCommits {...pull} />
      <PullComments pull={pull} place={place} />
      <FilesHead pull={pull} />
    </YStack>
  );
}

function FilesNote({ files }: { readonly files: ReturnType<typeof usePullFiles> }) {
  if (!files.isLoading) return <SavedDataNotes query={files} />;
  return (
    <View items="center" p="$4">
      <Waiting wordless label={t`Loading the files`} />
    </View>
  );
}

type LoadedPullProps = Omit<SummaryProps, 'age'> & {
  readonly query: ReturnType<typeof usePull>;
};

function LoadedPull({ place, pull, query }: LoadedPullProps) {
  const age = useAge(query);
  const { projectId, number } = place;
  const files = usePullFiles({ projectId, number }, pull.files > 0 ? pull.head : undefined);
  const { refreshing, refresh } = useManualRefresh(query.refetch);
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
      ListHeaderComponent={<Head pull={pull} place={place} age={age} />}
      ListFooterComponent={
        unlisted > 0 ? (
          <Text pt="$3" fontSize="$2" color="$textMuted">
            {plural(unlisted, {
              one: '# file more changed, which is only on GitHub.',
              other: '# files more changed, which are only on GitHub.',
            })}
          </Text>
        ) : (
          <FilesNote files={files} />
        )
      }
    />
  );
}

export function PullPage({ projectId, number }: PageProps) {
  const query = usePull({ projectId, number }, { follows: useIsFocused() });
  const { data } = query;
  const row = useOpenPulls(projectId, { enabled: false }).data?.items.find(
    (one) => one.number === number,
  );
  return (
    <View key={`${projectId} ${number}`} flex={1} bg="$background">
      <PullsHead
        title={t`Pull request #${number}`}
        back={t`Back to the pull requests`}
        onBack={() => openPulls(projectId)}
      />
      {isMissing(query.error) ? (
        <EmptyState
          title={t`There is no such pull request`}
          message={t`The number may belong to an issue, or the project is gone.`}
        />
      ) : data?.obstacle ? (
        <PullsObstacle
          projectId={projectId}
          obstacle={data.obstacle}
          nodeId={data.nodeId}
          look={query.refetch}
        />
      ) : (
        <QueryView
          query={query}
          loading={t`Asking GitHub…`}
          shape={<PullShape row={row} />}
          failed={t`Could not load the pull request`}
        >
          {({ pullRequest, nodeId = '', directory = '', ...ways }) =>
            pullRequest ? (
              <LoadedPull
                place={{ projectId, number, nodeId, directory }}
                pull={{ ...ways, ...pullRequest }}
                query={query}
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
