import type { Job } from '@tsynapse/api';
import { Activity, Bell, Bot, CalendarDays, SquareTerminal } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { deviceTimeZone, timeAgo, timeUntil } from '@/time/format-time';

import { whenWords } from '../later/moments';

import { JobSwitch } from './job-switch';
import { isFailing } from './job-text';
import { isDone, overText, waitText } from './prompt-text';
import { openJob, useJobMenu } from './use-job-menu';

const icons = {
  reminder: Bell,
  day_count: CalendarDays,
  health_check: Activity,
  agent_prompt: Bot,
  command: SquareTerminal,
} as const;

const cityOf = (timeZone: string) => timeZone.split('/').at(-1)?.replaceAll('_', ' ');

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
};

export function JobRow({ job, now, shown }: JobRowProps) {
  return (
    <XStack items="center" bg={shown ? '$accentSurface' : '$surface'}>
      <View flex={1} minW={0}>
        <Row
          title={job.name}
          titleLines={2}
          icon={icons[job.kind]}
          detail={planOf(job, now)}
          detailLines={3}
          problem={failureOf(job, now)}
          trailing={null}
          shown={shown}
          actions={useJobMenu(job, shown)}
          onPress={() => openJob(job)}
        />
      </View>
      {isDone(job) ? null : (
        <View px="$2">
          <JobSwitch job={job} />
        </View>
      )}
    </XStack>
  );
}
