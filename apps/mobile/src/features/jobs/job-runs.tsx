import { t } from '@lingui/core/macro';
import type { Job, JobRun } from '@tsynapse/api';
import { GroupPart, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import type { ReactElement } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { QueryList } from '@/queries/query-list';

import { isCommand } from './commands';
import { deliveryText } from './delivery-text';
import { runLabel, runLength, runState, runTime } from './job-text';
import { useJobRuns } from './jobs-queries';
import { SessionLink } from './prompt-target';
import { wokenText } from './prompt-text';
import { RunOutput } from './run-output';
import { MissedRun, WaitingRun } from './waiting-run';

const keyOf = ({ id }: JobRun) => id;
const triggers = {
  schedule: t`On schedule`,
  manual: t`By hand`,
  rule: t`By a rule`,
  tag: t`By a tag`,
};
const startOf = ({ trigger, startedBy }: JobRun) =>
  startedBy ? t`By “${startedBy}”` : triggers[trigger];

type RunRowProps = {
  readonly job: Job;
  readonly run: JobRun;
  readonly newest: boolean;
  readonly now: number;
  readonly delivery: string | undefined;
};

function RunRow({ job, run, newest, now, delivery }: RunRowProps) {
  const { exitCode } = run;
  const code = exitCode ? t`Code ${exitCode}` : undefined;
  const length = run.waited ? t`Waited for the computer` : runLength(run);
  const facts = [startOf(run), wokenText(run), code, run.waitUntil ? undefined : length]
    .filter(Boolean)
    .join(' · ');
  const printsNow = isCommand(job) && run.status === 'running' && !run.waitUntil;
  const saysMore = run.status !== 'succeeded' || !run.hasOutput;
  return (
    <LinedRow flexDirection="column" items="stretch" gap="$1">
      <XStack justify="space-between" flexWrap="wrap" gap="$2">
        <Text fontWeight="600" color={runState(run, job.kind).color}>
          {runLabel(run, job.kind)}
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
      {run.waitUntil ? <WaitingRun job={job} run={run} until={run.waitUntil} now={now} /> : null}
      {newest && run.computerAway ? <MissedRun job={job} /> : null}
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
    </LinedRow>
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
      query={runs}
      headerStays
      header={
        <YStack gap="$3" pb="$3">
          {header}
          <Text role="heading" px="$1" fontSize="$2" fontWeight="600" color="$textMuted">
            {t`History`}
          </Text>
        </YStack>
      }
      loading={t`Loading the history…`}
      shape={<SkeletonGroup />}
      shapes={1}
      failed={t`Could not load the history`}
      empty={{
        title: t`This job never ran`,
        message: t`Each run is listed here with its result.`,
        isPlain: true,
      }}
      renderItem={(run) => (
        <GroupPart first={run === data?.[0]} last={run === data?.at(-1)}>
          <RunRow
            job={job}
            run={run}
            newest={run === data?.[0]}
            now={now}
            delivery={deliveryText(run, nameOf, now)}
          />
        </GroupPart>
      )}
      keyOf={keyOf}
      listId={jobId}
      column="list"
      gap={0}
    />
  );
}
