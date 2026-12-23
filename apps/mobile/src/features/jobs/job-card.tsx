import type { Job } from '@tsynapse/api';
import { Button, Card } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { fullTime, timeAgo, timeHereAndIn, timeUntil } from '@/time/format-time';

import { JobSwitch } from './job-switch';
import { kindLabel, runState, subjectOf } from './job-text';
import { describeSchedule } from './schedule/schedule';
import { editJob, useJobActions } from './use-job-menu';

type JobCardProps = {
  readonly job: Job;
  readonly now: number;
  readonly onDelete?: () => () => void;
};

function nextRun({ enabled, nextRunAt, timeZone }: Job, now: number): string {
  if (!enabled) return 'Paused';
  if (!nextRunAt) return 'No next run';
  return `Next: ${timeHereAndIn(nextRunAt, timeZone, now)}, ${timeUntil(nextRunAt, now)}`;
}

function LastRun({ job: { lastRun }, now }: { readonly job: Job; readonly now: number }) {
  if (!lastRun) {
    return (
      <Text fontSize="$2" color="$textMuted">
        Never ran
      </Text>
    );
  }
  const { label, color } = runState(lastRun);
  const { startedAt, message } = lastRun;
  return (
    <YStack>
      <XStack gap="$2" flexWrap="wrap">
        <Text fontSize="$2" fontWeight="600" color={color}>
          {label}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {`${fullTime(startedAt, now)} (${timeAgo(startedAt, now)})`}
        </Text>
      </XStack>
      {message ? (
        <Text fontSize="$2" color="$textMuted" numberOfLines={3}>
          {message}
        </Text>
      ) : null}
    </YStack>
  );
}

export function JobCard({ job, now, onDelete }: JobCardProps) {
  const { askAndDelete, deleting, run, running } = useJobActions(job);

  return (
    <Card>
      <XStack justify="space-between" items="center" gap="$3">
        <Text role="heading" flex={1} fontWeight="700" fontSize="$5" numberOfLines={3}>
          {job.name}
        </Text>
        <JobSwitch job={job} />
      </XStack>
      <Text color="$textMuted">{`${kindLabel(job.kind)} · ${describeSchedule(job.schedule)}`}</Text>
      <Text fontSize="$2" color="$textMuted">
        {subjectOf(job)}
      </Text>
      <Text fontSize="$2" color="$textMuted">
        {nextRun(job, now)}
      </Text>
      <LastRun job={job} now={now} />
      <XStack justify="flex-end" flexWrap="wrap" gap="$2" mt="$2">
        <Button
          look="dangerGhost"
          px="$3"
          aria-label={`Delete ${job.name}`}
          busy={deleting}
          onPress={() => void askAndDelete(onDelete?.())}
        >
          Delete
        </Button>
        <Button look="ghost" px="$3" aria-label={`Edit ${job.name}`} onPress={() => editJob(job)}>
          Edit
        </Button>
        <Button
          look="primary"
          px="$3"
          aria-label={`Run ${job.name} now`}
          busy={running}
          onPress={running ? undefined : run}
        >
          {running ? 'Running…' : 'Run now'}
        </Button>
      </XStack>
    </Card>
  );
}
