import type { Job } from '@tsynapse/api';
import { Activity, Bell, CalendarDays } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { deviceTimeZone, timeAgo, timeUntil } from '@/time/format-time';

import { JobSwitch } from './job-switch';
import { isFailing } from './job-text';
import { describeSchedule } from './schedule/schedule';
import { openJob, useJobMenu } from './use-job-menu';

const icons = { reminder: Bell, day_count: CalendarDays, health_check: Activity } as const;

function planOf({ enabled, nextRunAt, schedule, timeZone, lastRun }: Job, now: number): string {
  const zone = timeZone === deviceTimeZone() ? '' : ` (${timeZone})`;
  const next = enabled && nextRunAt ? `next ${timeUntil(nextRunAt, now)}` : undefined;
  const state = lastRun?.status === 'running' ? 'running now' : next;
  return [`${describeSchedule(schedule)}${zone}`, state].filter(Boolean).join(' · ');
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
          icon={icons[job.kind]}
          detail={planOf(job, now)}
          problem={failureOf(job, now)}
          trailing={null}
          shown={shown}
          actions={useJobMenu(job, shown)}
          onPress={() => openJob(job)}
        />
      </View>
      <View px="$2">
        <JobSwitch job={job} />
      </View>
    </XStack>
  );
}
