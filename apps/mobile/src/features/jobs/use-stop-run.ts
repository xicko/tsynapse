import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { confirm } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { refreshJobs } from './jobs-queries';
import { jobKeys } from './keys';

type RunToStop = {
  readonly jobId: string;
  readonly runId: string;
  readonly name: string;
  readonly waits?: boolean;
};

const questionAbout = (name: string, waits: boolean): Parameters<typeof confirm>[0] =>
  waits
    ? {
        title: t`Take off ${name}?`,
        message: t`It does not run when the computer is back.`,
        confirmLabel: t`Take off`,
        icon: 'takeBack',
        because: 'lost',
      }
    : {
        title: t`Stop ${name}?`,
        message: t`What it did so far stays, also when it is half done.`,
        confirmLabel: t`Stop`,
        icon: 'stop',
        because: 'lost',
      };

export function useStopRun({ jobId, runId, name, waits = false }: RunToStop) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutate, isPending } = useSingleMutation({
    mutationKey: jobKeys.stop(runId),
    mutationFn: () =>
      unwrap(api.POST('/jobs/{jobId}/runs/{runId}/stop', { params: { path: { jobId, runId } } })),
    onError: (error) =>
      showFailure(waits ? t`${name} was not taken off` : t`${name} was not stopped`, error),
    onSettled: () => refreshJobs(queryClient),
  });
  const stop = async () => {
    if (await confirm(questionAbout(name, waits))) mutate();
  };
  return { stop, stopping: isPending };
}
