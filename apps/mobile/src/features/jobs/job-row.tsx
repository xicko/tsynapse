import type { Job } from '@tsynapse/api';
import { Activity, Bell, Bot, CalendarDays, Play } from '@tamagui/lucide-icons';
import { IconButton, Row } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { deviceTimeZone, timeAgo, timeUntil } from '@/time/format-time';

import { useNode } from '../nodes/nodes-queries';
import { whenWords } from '../later/moments';

import { iconOf, isCommand, isPressed } from './commands';
import { JobSwitch } from './job-switch';
import { isFailing, lastEndOf, problemOfCommand } from './job-text';
import { isDone, overText, waitText } from './prompt-text';
import { openJob, useJobActions, useJobMenu } from './use-job-menu';

const icons = {
  reminder: Bell,
  day_count: CalendarDays,
  health_check: Activity,
  agent_prompt: Bot,
} as const;

const cityOf = (timeZone: string) => timeZone.split('/').at(-1)?.replaceAll('_', ' ');

function commandState(job: Job, now: number): string | undefined {
  if (job.waitsForYes) return undefined;
  if (isPressed(job)) return lastEndOf(job, now);
  return planOf(job, now);
}

function planOf(job: Job, now: number): string {
  const { enabled, nextRunAt, runAt, timeZone, lastRun } = job;
  const zone = runAt || timeZone === deviceTimeZone() ? '' : ` (${cityOf(timeZone)})`;
  const next = enabled && nextRunAt ? `next ${timeUntil(nextRunAt, now)}` : overText(job);
  const state = (lastRun && waitText(lastRun)) ?? next;
  return [`${whenWords(job, now)}${zone}`, state].filter(Boolean).join(' · ');
}

function failureOf(job: Job, now: number): string | undefined {
  if (!job.lastRun || !isFailing(job)) return undefined;
  const { startedAt, message } = job.lastRun;
  return [`Failed ${timeAgo(startedAt, now)}`, message].filter(Boolean).join(' · ');
}

type JobRowProps = {
  readonly job: Job;
  readonly now: number;
  readonly shown?: boolean | undefined;
  readonly saysWhere?: boolean;
};

function End({ job }: Pick<JobRowProps, 'job'>) {
  const { run, running } = useJobActions(job);
  if (isDone(job) || job.waitsForYes) return null;
  return (
    <View px="$2">
      {isCommand(job) ? (
        <IconButton
          label={`Run ${job.name}`}
          icon={Play}
          busy={running}
          onPress={() => void run()}
        />
      ) : (
        <JobSwitch job={job} />
      )}
    </View>
  );
}

export function JobRow({ job, now, shown, saysWhere = true }: JobRowProps) {
  const { command } = job.parameters;
  const computer = useNode(command?.nodeId ?? '')?.displayName;
  const where = saysWhere && computer ? `On ${computer}` : undefined;
  const detail = command
    ? [where, commandState(job, now)].filter(Boolean).join(' · ')
    : planOf(job, now);
  return (
    <XStack items="center" bg={shown ? '$accentSurface' : '$surface'}>
      <View flex={1} minW={0}>
        <Row
          title={job.name}
          titleLines={2}
          icon={job.kind === 'command' ? iconOf(command) : icons[job.kind]}
          detail={detail}
          detailLines={3}
          problem={isCommand(job) ? problemOfCommand(job, now) : failureOf(job, now)}
          trailing={null}
          shown={shown}
          actions={useJobMenu(job, shown)}
          onPress={() => openJob(job)}
        />
      </View>
      <End job={job} />
    </XStack>
  );
}
