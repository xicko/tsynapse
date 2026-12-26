import type { JobRun } from '@tsynapse/api';
import { FadeIn, GroupPart, Reveal, StaleNotice } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { loadMore } from '@/queries/load-more';
import { MovingRowView } from '@/queries/moving-row-view';
import { ListFooter } from '@/queries/query-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useMovingRows } from '@/queries/use-moving-rows';
import { useProblem } from '@/queries/use-problem';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { deliveryText } from './delivery-text';
import { runLabel, runLength, runState, runTime } from './job-text';
import { useJobRuns } from './jobs-queries';
import { SessionLink } from './prompt-target';
import { wokenText } from './prompt-text';

const shortWait = 200;
const keyOf = ({ id }: JobRun) => id;
const triggers = { schedule: 'On schedule', manual: 'By hand' } as const;

type RunRowProps = {
  readonly run: JobRun;
  readonly now: number;
  readonly delivery: string | undefined;
};

function RunRow({ run, now, delivery }: RunRowProps) {
  const facts = [triggers[run.trigger], wokenText(run), runLength(run)].filter(Boolean).join(' · ');
  return (
    <YStack px="$4" py="$3" gap="$1" borderTopWidth={1} borderColor="$borderColor">
      <XStack justify="space-between" flexWrap="wrap" gap="$2">
        <Text fontWeight="600" color={runState(run).color}>
          {runLabel(run)}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {facts}
        </Text>
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {runTime(run, now)}
      </Text>
      {run.message ? <Text select="text">{run.message}</Text> : null}
      {delivery ? (
        <Text fontSize="$2" color="$textMuted">
          {delivery}
        </Text>
      ) : null}
      {run.sessionId ? (
        <View pt="$1">
          <SessionLink sessionId={run.sessionId} />
        </View>
      ) : null}
    </YStack>
  );
}

type JobRunsProps = {
  readonly jobId: string;
  readonly now: number;
  readonly header: ReactElement;
};

export function JobRuns({ jobId, now, header }: JobRunsProps) {
  const runs = useJobRuns(jobId);
  const { nameOf } = useTailnetDevices();
  const { data, error, isPending, isFetchNextPageError, isFetchingNextPage } = runs;
  const { refreshing, refresh } = useManualRefresh(runs.refetch);
  const problem = useProblem(isFetchNextPageError ? null : error);
  const loadNextPage = () => void loadMore(runs);
  const { rows, markClosed } = useMovingRows({ rows: data ?? [], keyOf, listId: jobId });
  const nothing = problem ? undefined : 'This job never ran.';

  return (
    <FlatList
      testID="job-runs"
      data={rows}
      keyExtractor={({ key }) => key}
      renderItem={({ item: { key, row, moves } }) => (
        <MovingRowView moves={moves} onClosed={() => markClosed(key)}>
          <GroupPart first={row === data?.[0]} last={row === data?.at(-1)}>
            <RunRow run={row} now={now} delivery={deliveryText(row, nameOf, now)} />
          </GroupPart>
        </MovingRowView>
      )}
      contentContainerStyle={{
        ...columnStyle('list'),
        paddingTop: pageEdge,
        paddingBottom: spaceBelow,
      }}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
      onEndReached={isFetchNextPageError ? undefined : loadNextPage}
      ListHeaderComponent={
        <YStack gap="$3" pb="$3">
          {header}
          <Text role="heading" px="$1" fontSize="$2" fontWeight="600" color="$textMuted">
            History
          </Text>
          <Reveal open={problem !== undefined} inGap="$3">
            <StaleNotice
              message={data ? `${problem} Showing saved data.` : (problem ?? '')}
              onRetry={() => void runs.refetch()}
            />
          </Reveal>
        </YStack>
      }
      ListEmptyComponent={
        isPending && !problem ? (
          <FadeIn after={shortWait}>
            <Spinner color="$color" />
          </FadeIn>
        ) : (
          <Text color="$textMuted">{nothing}</Text>
        )
      }
      ListFooterComponent={
        <ListFooter
          loading={isFetchingNextPage}
          failed={isFetchNextPageError}
          onRetry={loadNextPage}
        />
      }
    />
  );
}
