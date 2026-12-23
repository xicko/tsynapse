import type { JobRun } from '@tsynapse/api';
import { GroupPart, StaleNotice } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Spinner, Text, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { loadMore } from '@/queries/load-more';
import { ListFooter } from '@/queries/query-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useProblem } from '@/queries/use-problem';
import { exactTime, timeAgo } from '@/time/format-time';

import { runLength, runState } from './job-text';
import { useJobRuns } from './jobs-queries';

const triggers = { schedule: 'On schedule', manual: 'By hand' } as const;

function RunRow({ run, now }: { readonly run: JobRun; readonly now: number }) {
  const { label, color } = runState(run);
  const facts = [triggers[run.trigger], runLength(run)].filter(Boolean).join(' · ');
  return (
    <YStack px="$4" py="$3" gap="$1" borderTopWidth={1} borderColor="$borderColor">
      <XStack justify="space-between" flexWrap="wrap" gap="$2">
        <Text fontWeight="600" color={color}>
          {label}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {facts}
        </Text>
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {`${exactTime(run.startedAt, now)} (${timeAgo(run.startedAt, now)})`}
      </Text>
      {run.message ? <Text select="text">{run.message}</Text> : null}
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
  const { data, error, isPending, isFetchNextPageError, isFetchingNextPage } = runs;
  const { refreshing, refresh } = useManualRefresh(runs.refetch);
  const problem = useProblem(isFetchNextPageError ? null : error);
  const loadNextPage = () => void loadMore(runs);
  const nothing = problem ? undefined : 'This job never ran.';

  return (
    <FlatList
      testID="job-runs"
      data={data}
      keyExtractor={({ id }) => id}
      renderItem={({ item, index }) => (
        <GroupPart first={index === 0} last={index === (data?.length ?? 0) - 1}>
          <RunRow run={item} now={now} />
        </GroupPart>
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
          {problem ? (
            <StaleNotice
              message={data ? `${problem} Showing saved data.` : problem}
              onRetry={() => void runs.refetch()}
            />
          ) : null}
        </YStack>
      }
      ListEmptyComponent={
        isPending && !problem ? (
          <Spinner color="$color" />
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
