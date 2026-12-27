import type { Job, JobRun } from '@tsynapse/api';
import { FadeIn, GroupPart, Reveal, StaleNotice } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { QueryList } from '@/queries/query-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { isCommand } from './commands';
import { deliveryText } from './delivery-text';
import { runLabel, runLength, runState, runTime } from './job-text';
import { useJobRuns } from './jobs-queries';
import { SessionLink } from './prompt-target';
import { wokenText } from './prompt-text';
import { RunOutput } from './run-output';

const keyOf = ({ id }: JobRun) => id;
const triggers = { schedule: 'On schedule', manual: 'By hand' } as const;

type RunRowProps = {
  readonly job: Job;
  readonly run: JobRun;
  readonly newest: boolean;
  readonly now: number;
  readonly delivery: string | undefined;
};

function RunRow({ job, run, newest, now, delivery }: RunRowProps) {
  const { exitCode } = run;
  const code = exitCode ? `Code ${exitCode}` : undefined;
  const facts = [triggers[run.trigger], wokenText(run), code, runLength(run)]
    .filter(Boolean)
    .join(' · ');
  const printsNow = isCommand(job) && run.status === 'running';
  const saysMore = run.status !== 'succeeded' || !run.hasOutput;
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
      {run.message && saysMore ? <Text select="text">{run.message}</Text> : null}
      {run.hasOutput || printsNow ? (
        <RunOutput jobId={job.id} name={job.name} run={run} opens={newest} />
      ) : null}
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
  readonly job: Job;
  readonly now: number;
  readonly header: ReactElement;
};

export function JobRuns({ job, now, header }: JobRunsProps) {
  const { id: jobId } = job;
  const runs = useJobRuns(jobId);
  const { nameOf } = useTailnetDevices();
  const { data } = runs;
  return (
    <QueryList
      testID="job-runs"
      data={rows}
      keyExtractor={({ key }) => key}
      renderItem={({ item: { key, row, moves } }) => (
        <MovingRowView moves={moves} onClosed={() => markClosed(key)}>
          <GroupPart first={row === data?.[0]} last={row === data?.at(-1)}>
            <RunRow
              job={job}
              run={row}
              newest={row === data?.[0]}
              now={now}
              delivery={deliveryText(row, nameOf, now)}
            />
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
        </YStack>
      }
      loading="Loading the history…"
      failed="Could not load the history"
      empty={{ title: 'This job never ran', message: 'Each run is listed here with its result.' }}
      renderItem={(run) => (
        <GroupPart first={run === data?.[0]} last={run === data?.at(-1)}>
          <RunRow run={run} now={now} delivery={deliveryText(run, nameOf, now)} />
        </GroupPart>
      )}
      keyOf={keyOf}
      listId={jobId}
      column="list"
      gap={0}
    />
  );
}
