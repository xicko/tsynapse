import type { Job } from '@tsynapse/api';
import { Activity, Bell, CalendarDays } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View, XStack } from 'tamagui';

import { deviceTimeZone, timeAgo, timeUntil } from '@/time/format-time';

import { JobSwitch } from './job-switch';
import { isFailing } from './job-text';
import { describeSchedule } from './schedule/schedule';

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

export function JobRow({ job, now }: { readonly job: Job; readonly now: number }) {
  return (
    <XStack items="center">
      <View flex={1} minW={0}>
        <Row
          title={job.name}
          icon={icons[job.kind]}
          detail={planOf(job, now)}
          problem={failureOf(job, now)}
          trailing={null}
          onPress={() => router.push({ pathname: '/jobs/[jobId]', params: { jobId: job.id } })}
        />
      </View>
      <View px="$2">
        <JobSwitch job={job} />
      </View>
    </XStack>
  );
}
