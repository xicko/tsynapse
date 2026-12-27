import { useQueryClient } from '@tanstack/react-query';
import { confirm } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { refreshJobs } from './jobs-queries';
import { jobKeys } from './keys';

type RunToStop = { readonly jobId: string; readonly runId: string; readonly name: string };

export function useStopRun({ jobId, runId, name }: RunToStop) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutate, isPending } = useSingleMutation({
    mutationKey: jobKeys.stop(runId),
    mutationFn: () =>
      unwrap(api.POST('/jobs/{jobId}/runs/{runId}/stop', { params: { path: { jobId, runId } } })),
    onError: (error) => showFailure(`${name} was not stopped`, error),
    onSettled: () => refreshJobs(queryClient),
  });
  const stop = async () => {
    const agreed = await confirm({
      title: `Stop ${name}?`,
      message: 'What it did so far stays, also when it is half done.',
      confirmLabel: 'Stop',
      destroys: true,
    });
    if (agreed) mutate();
  };
  return { stop, stopping: isPending };
}
