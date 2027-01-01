import { t } from '@lingui/core/macro';
import type { Job, JobCommand } from '@tsynapse/api';
import { Button, Card, Group, Text } from '@tsynapse/ui';
import { PenLine } from '@tamagui/lucide-icons';
import { View, XStack, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { DeleteButton } from '@/components/delete-button';
import { useHasDetails } from '@/navigation/layout-store';
import { PlainText } from '@/components/plain-text-view';
import { TileChoice } from '@/components/tile-choice';
import { fullTime, timeAgo, timeHereAndIn, timeUntil } from '@/time/format-time';

import { useComputers } from '../agents/use-computers';
import { whenWords } from '../later/moments';

import { CommandYes } from './command-yes';
import { isPressed } from './commands';
import { JobSwitch } from './job-switch';
import { kindLabel, runState, subjectOf } from './job-text';
import { canRun, isDone, limitText, overText } from './prompt-text';
import { PromptTarget } from './prompt-target';
import { hoursInWords } from './when-away';
import { editJob, useJobActions } from './use-job-menu';

type JobCardProps = {
  readonly job: Job;
  readonly now: number;
  readonly onDelete?: () => () => void;
};

function nextRun(job: Job, now: number): string | undefined {
  const { enabled, nextRunAt, timeZone } = job;
  if (isPressed(job) || job.waitsForYes) return undefined;
  if (!enabled) return overText(job) ?? t`Paused`;
  if (!nextRunAt) return t`No next run`;
  const time = timeHereAndIn(nextRunAt, timeZone, now);
  const span = timeUntil(nextRunAt, now);
  return t`Next: ${time}, ${span}`;
}

function LastRun({ job: { lastRun, kind }, now }: { readonly job: Job; readonly now: number }) {
  if (!lastRun) {
    return (
      <Text fontSize="$2" color="$textMuted">
        {t`Never ran`}
      </Text>
    );
  }
  const { label, color } = runState(lastRun, kind);
  const { startedAt, message, status } = lastRun;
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
          {status === 'running' ? t`Waits, because ${message}` : message}
        </Text>
      ) : null}
    </YStack>
  );
}

type SubjectProps = { readonly command: JobCommand; readonly computer: string };

function CommandSubject({ command: { folder, line, waitHours }, computer }: SubjectProps) {
  const time = waitHours ? hoursInWords(waitHours) : undefined;
  const where = folder ? t`On ${computer}, in ${folder}` : t`On ${computer}`;
  return (
    <YStack gap="$2">
      <Text fontSize="$2" color="$textMuted">
        {time ? [where, t`Waits up to ${time}`].join(' · ') : where}
      </Text>
      <View bg="$field" rounded="$4" p="$3">
        <PlainText code fontSize="$2">
          {line}
        </PlainText>
      </View>
    </YStack>
  );
}

export function JobCard({ job, now, onDelete }: JobCardProps) {
  const { askAndDelete, deleting, run, running } = useJobActions(job);
  const isBeside = useHasDetails();
  const { name } = job;
  const { command } = job.parameters;
  const { commandTile } = tsynapseNative;
  const computer = useComputers().nameOf(command?.nodeId ?? '');
  const when = [nextRun(job, now), limitText(job)].filter(Boolean).join(' · ');

  return (
    <Card>
      <XStack justify="space-between" items="center" gap="$3">
        <Text role="heading" flex={1} fontWeight="700" fontSize="$5" numberOfLines={3}>
          {name}
        </Text>
        {isDone(job) || isPressed(job) || job.waitsForYes ? null : <JobSwitch job={job} />}
      </XStack>
      <Text color="$textMuted">{`${kindLabel(job.kind)} · ${whenWords(job, now)}`}</Text>
      {command ? <CommandSubject command={command} computer={computer} /> : null}
      {!command && subjectOf(job) ? (
        <Text fontSize="$2" color="$textMuted" numberOfLines={12}>
          {subjectOf(job)}
        </Text>
      ) : null}
      {job.parameters.agent ? <PromptTarget agent={job.parameters.agent} /> : null}
      {when ? (
        <Text fontSize="$2" color="$textMuted">
          {when}
        </Text>
      ) : null}
      <LastRun job={job} now={now} />
      {job.waitsForYes ? <CommandYes job={job} computer={computer} /> : null}
      {command && commandTile && !job.waitsForYes ? (
        <Group>
          <TileChoice
            tiles={commandTile}
            tileName={t`Run a command`}
            id={job.id}
            name={name}
            does={t`It runs this command`}
            offers={t`Run it from there`}
          />
        </Group>
      ) : null}
      <XStack justify="flex-end" flexWrap="wrap" gap="$2" mt="$2">
        <DeleteButton
          px="$3"
          marginInlineEnd="auto"
          aria-label={t`Delete ${name}`}
          busy={deleting}
          onPress={() => void askAndDelete(onDelete?.())}
        />
        <Button
          look="outline"
          px="$3"
          icon={PenLine}
          aria-label={t`Edit ${name}`}
          onPress={() => editJob(job)}
        >
          {t`Edit`}
        </Button>
        {canRun(job) ? (
          <Button
            look={isBeside ? 'outline' : 'primary'}
            px="$3"
            aria-label={t`Run ${name} now`}
            busy={running}
            onPress={running ? undefined : () => void run()}
          >
            {running ? t`Running…` : t`Run now`}
          </Button>
        ) : null}
      </XStack>
    </Card>
  );
}
