import type { JobRun } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { Square } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { PrintedText } from '@/components/printed-text';
import { CopyButton } from '@/features/devices/copy-button';
import { formatBytes } from '@/features/files/file-facts';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import { QueryView } from '@/queries/query-view';

import { jobKeys } from './keys';
import { useStopRun } from './use-stop-run';

const whileItRuns = 1_500;

type RunProps = { readonly jobId: string; readonly run: Pick<JobRun, 'id' | 'status'> };

function useRunOutput({ jobId, run: { id: runId, status } }: RunProps) {
  const { api } = useHub();
  const isRunning = status === 'running';
  return useQuery({
    queryKey: jobKeys.output(jobId, runId, isRunning),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/jobs/{jobId}/runs/{runId}/output', {
          params: { path: { jobId, runId } },
          signal,
        }),
      ),
    staleTime: isRunning ? 0 : Infinity,
    refetchInterval: isRunning ? whileItRuns : false,
  });
}

function Printed(props: RunProps) {
  const query = useRunOutput(props);
  const isRunning = props.run.status === 'running';
  if (isRunning && isMissing(query.error)) return null;
  return (
    <QueryView
      query={query}
      loading="Loading the output…"
      failed="Could not load the output"
      fits="content"
    >
      {({ text, leftOut }) => (
        <YStack gap="$2" bg="$field" rounded="$4" p="$3">
          {leftOut ? (
            <Text fontSize="$2" color="$textMuted">
              {`${formatBytes(leftOut)} before this are not kept`}
            </Text>
          ) : null}
          {isRunning && !text ? (
            <Text fontSize="$2" color="$textMuted">
              It printed nothing yet
            </Text>
          ) : (
            <PrintedText>{text}</PrintedText>
          )}
          {text ? <CopyButton label="Copy" text={text} /> : null}
        </YStack>
      )}
    </QueryView>
  );
}

function StopButton({ jobId, name, run }: RunProps & { readonly name: string }) {
  const { stop, stopping } = useStopRun({ jobId, name, runId: run.id });
  return (
    <Button
      look="outline"
      icon={Square}
      aria-label={`Stop ${name}`}
      busy={stopping}
      onPress={() => void stop()}
    >
      Stop
    </Button>
  );
}

type RunOutputProps = RunProps & { readonly name: string; readonly opens: boolean };

export function RunOutput({ jobId, name, run, opens }: RunOutputProps) {
  const [open, setOpen] = useState(opens);
  return (
    <YStack gap="$2" pt="$1">
      <Reveal open={open} inGap="$2">
        <Printed jobId={jobId} run={run} />
      </Reveal>
      <XStack gap="$2" flexWrap="wrap">
        <Button look="outline" aria-expanded={open} onPress={() => setOpen(!open)}>
          {open ? 'Hide the output' : 'Show the output'}
        </Button>
        {run.status === 'running' ? <StopButton jobId={jobId} name={name} run={run} /> : null}
      </XStack>
    </YStack>
  );
}
