import type { Job } from '@tsynapse/api';
import { Card, confirm } from '@tsynapse/ui';
import { router } from 'expo-router';
import { SheetManager } from 'react-native-actions-sheet';
import { Button, Text, XStack, YStack } from 'tamagui';

import { exactTime, relativeTime, timeAgo, timeInZone } from '@/time/format-time';

import { JobSwitch } from './job-switch';
import { kindLabel, runState, subjectOf } from './job-text';
import { useDeleteJob, useRunJob } from './jobs-queries';
import { describeSchedule } from './schedule/schedule';

type JobCardProps = {
  readonly job: Job;
  readonly now: number;
  readonly opensHistory?: boolean;
  readonly onDeleted?: () => void;
};

function nextRun({ enabled, nextRunAt, timeZone }: Job, now: number): string {
  if (!enabled) return 'Paused';
  if (!nextRunAt) return 'No next run';
  return `Next: ${timeInZone(nextRunAt, timeZone, now)}, ${relativeTime(nextRunAt, now)}`;
}

function LastRun({ job: { lastRun }, now }: { readonly job: Job; readonly now: number }) {
  if (!lastRun) {
    return (
      <Text fontSize="$2" color="$color9">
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
        <Text fontSize="$2" color="$color9">
          {`${exactTime(startedAt, now)} (${timeAgo(startedAt, now)})`}
        </Text>
      </XStack>
      {message ? (
        <Text fontSize="$2" color="$color9" numberOfLines={3}>
          {message}
        </Text>
      ) : null}
    </YStack>
  );
}

export function JobCard({ job, now, opensHistory = false, onDeleted }: JobCardProps) {
  const remove = useDeleteJob(job);
  const run = useRunJob(job);
  const running = run.isPending || job.lastRun?.status === 'running';

  const askAndDelete = async () => {
    const agreed = await confirm({
      title: `Delete ${job.name}?`,
      message: 'Its history goes too.',
      confirmLabel: 'Delete',
    });
    if (agreed) remove.mutate(undefined, { onSuccess: onDeleted });
  };

  return (
    <Card>
      <XStack justify="space-between" items="center" gap="$3">
        <Text role="heading" flex={1} fontWeight="700" fontSize="$5" numberOfLines={3}>
          {job.name}
        </Text>
        <JobSwitch job={job} />
      </XStack>
      <Text color="$color10">{`${kindLabel(job.kind)} · ${describeSchedule(job.schedule)}`}</Text>
      <Text fontSize="$2" color="$color10" numberOfLines={opensHistory ? 2 : undefined}>
        {subjectOf(job)}
      </Text>
      <Text fontSize="$2" color="$color10">
        {nextRun(job, now)}
      </Text>
      <LastRun job={job} now={now} />
      <XStack justify="flex-end" flexWrap="wrap" gap="$2" mt="$2">
        <Button
          chromeless
          px="$3"
          color="$red9"
          aria-label={`Delete ${job.name}`}
          disabled={remove.isPending}
          aria-disabled={remove.isPending}
          aria-busy={remove.isPending}
          onPress={() => void askAndDelete()}
        >
          Delete
        </Button>
        <Button
          chromeless
          px="$3"
          aria-label={`Edit ${job.name}`}
          onPress={() => void SheetManager.show('job-sheet', { payload: { job } })}
        >
          Edit
        </Button>
        {opensHistory ? (
          <Button
            chromeless
            px="$3"
            aria-label={`History of ${job.name}`}
            onPress={() => router.push({ pathname: '/jobs/[jobId]', params: { jobId: job.id } })}
          >
            History
          </Button>
        ) : null}
        <Button
          themeInverse
          px="$3"
          aria-label={`Run ${job.name} now`}
          disabled={running}
          aria-disabled={running}
          aria-busy={running}
          onPress={running ? undefined : () => run.mutate()}
        >
          {running ? 'Running…' : 'Run now'}
        </Button>
      </XStack>
    </Card>
  );
}
