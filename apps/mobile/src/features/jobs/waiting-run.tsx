import { t } from '@lingui/core/macro';
import type { Job, JobRun } from '@tsynapse/api';
import { Clock, X } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack } from 'tamagui';

import { untilTime } from '@/time/format-time';

import { useRunWhenBack } from './use-run-when-back';
import { useStopRun } from './use-stop-run';
import { hoursInWords } from './when-away';

type HowLongProps = { readonly text: string; readonly children: ReactNode };

function HowLong({ text, children }: HowLongProps) {
  return (
    <XStack items="center" justify="space-between" flexWrap="wrap" gap="$2">
      <Text fontSize="$2" color="$textMuted">
        {text}
      </Text>
      {children}
    </XStack>
  );
}

type WaitingRunProps = {
  readonly job: Pick<Job, 'id' | 'name'>;
  readonly run: Pick<JobRun, 'id'>;
  readonly until: string;
  readonly now: number;
};

export function WaitingRun({ job, run, until, now }: WaitingRunProps) {
  const { name } = job;
  const time = untilTime(until, now);
  const { stop, stopping } = useStopRun({
    jobId: job.id,
    runId: run.id,
    name,
    waits: true,
  });
  return (
    <HowLong text={t`Waits until ${time}`}>
      <Button
        look="outline"
        icon={X}
        aria-label={t`Take off ${name}`}
        busy={stopping}
        onPress={() => void stop()}
      >
        {t`Take off`}
      </Button>
    </HowLong>
  );
}

export function MissedRun({ job }: { readonly job: Job }) {
  const { offered, hours, starting, start } = useRunWhenBack(job);
  if (!offered) return null;
  const { name } = job;
  const time = hoursInWords(hours);
  return (
    <HowLong text={t`Waits up to ${time}`}>
      <Button
        look="outline"
        icon={Clock}
        aria-label={t`Run ${name} when it is back`}
        busy={starting}
        onPress={() => void start()}
      >
        {t`Run when it is back`}
      </Button>
    </HowLong>
  );
}
