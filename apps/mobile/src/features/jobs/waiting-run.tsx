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
  const { stop, stopping } = useStopRun({
    jobId: job.id,
    runId: run.id,
    name: job.name,
    waits: true,
  });
  return (
    <HowLong text={`Waits until ${untilTime(until, now)}`}>
      <Button
        look="outline"
        icon={X}
        aria-label={`Take off ${job.name}`}
        busy={stopping}
        onPress={() => void stop()}
      >
        Take off
      </Button>
    </HowLong>
  );
}

export function MissedRun({ job }: { readonly job: Job }) {
  const { offered, hours, starting, start } = useRunWhenBack(job);
  if (!offered) return null;
  return (
    <HowLong text={`Waits up to ${hoursInWords(hours)}`}>
      <Button
        look="outline"
        icon={Clock}
        aria-label={`Run ${job.name} when it is back`}
        busy={starting}
        onPress={() => void start()}
      >
        Run when it is back
      </Button>
    </HowLong>
  );
}
