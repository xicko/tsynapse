import type { Job, JobRun } from '@tsynapse/api';
import { X } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { comingTime } from '@/time/format-time';

import { useStopRun } from './use-stop-run';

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
    <XStack items="center" justify="space-between" flexWrap="wrap" gap="$2">
      <Text fontSize="$2" color="$textMuted">
        {`Waits until ${comingTime(until, now)}`}
      </Text>
      <Button
        look="outline"
        icon={X}
        aria-label={`Take off ${job.name}`}
        busy={stopping}
        onPress={() => void stop()}
      >
        Take off
      </Button>
    </XStack>
  );
}
