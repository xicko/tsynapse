import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';
import { Activity, Bell, Bot, CalendarDays, Play } from '@tamagui/lucide-icons';
import { IconButton, Row } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { useTellMissing } from '@/queries/missing-parts';
import { deviceTimeZone, timeUntil } from '@/time/format-time';

import { useNodes } from '../nodes/nodes-queries';
import { whenWords } from '../later/moments';

import { iconOf, isCommand, isPressed } from './commands';
import { JobSwitch } from './job-switch';
import { failedText, isFailing, lastEndOf, problemOfCommand } from './job-text';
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
  const time = enabled && nextRunAt ? timeUntil(nextRunAt, now) : undefined;
  const next = time ? t`next ${time}` : overText(job);
  const state = (lastRun && waitText(lastRun)) ?? next;
  return [`${whenWords(job, now)}${zone}`, state].filter(Boolean).join(' · ');
}

function failureOf(job: Job, now: number): string | undefined {
  return job.lastRun && isFailing(job) ? failedText(job.lastRun, now) : undefined;
}

type JobRowProps = {
  readonly job: Job;
  readonly now: number;
  readonly shown?: boolean | undefined;
  readonly isAtComputer?: boolean;
};

function End({ job }: Pick<JobRowProps, 'job'>) {
  const { name } = job;
  const { run, running } = useJobActions(job);
  if (isDone(job) || job.waitsForYes) return null;
  return isCommand(job) ? (
    <View px="$2">
      <IconButton label={t`Run ${name}`} icon={Play} busy={running} onPress={() => void run()} />
    </View>
  ) : (
    <View paddingInlineEnd="$4">
      <JobSwitch job={job} />
    </View>
  );
}

export function JobRow({ job, now, shown, isAtComputer = false }: JobRowProps) {
  const { command } = job.parameters;
  const nodes = useNodes();
  useTellMissing(nodes, t`computers`, !isAtComputer && command !== undefined);
  const computer = nodes.data?.find(({ id }) => id === command?.nodeId)?.displayName;
  const where = !isAtComputer && computer ? t`On ${computer}` : undefined;
  const isBelowItsHeading = job.waitsForYes && !isAtComputer;
  const problem = isCommand(job) ? problemOfCommand(job, now) : failureOf(job, now);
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
          problem={isBelowItsHeading ? undefined : problem}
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
