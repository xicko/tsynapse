import type { JobRun } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { Button, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';

import { PrintedText } from '@/components/printed-text';
import { CopyButton } from '@/features/devices/copy-button';
import { formatBytes } from '@/features/files/file-facts';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { QueryView } from '@/queries/query-view';

import { jobKeys } from './keys';

type RunProps = { readonly jobId: string; readonly runId: JobRun['id'] };

function useRunOutput({ jobId, runId }: RunProps) {
  const { api } = useHub();
  return useQuery({
    queryKey: jobKeys.output(jobId, runId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/jobs/{jobId}/runs/{runId}/output', {
          params: { path: { jobId, runId } },
          signal,
        }),
      ),
    staleTime: Infinity,
  });
}

function Printed(props: RunProps) {
  const query = useRunOutput(props);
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
          <PrintedText>{text}</PrintedText>
          <CopyButton label="Copy" text={text} />
        </YStack>
      )}
    </QueryView>
  );
}

type RunOutputProps = RunProps & { readonly opens: boolean };

export function RunOutput({ jobId, runId, opens }: RunOutputProps) {
  const [open, setOpen] = useState(opens);
  return (
    <YStack gap="$2" pt="$1">
      <Reveal open={open} inGap="$2">
        <Printed jobId={jobId} runId={runId} />
      </Reveal>
      <Button look="outline" self="flex-start" aria-expanded={open} onPress={() => setOpen(!open)}>
        {open ? 'Hide the output' : 'Show the output'}
      </Button>
    </YStack>
  );
}
