import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';

import { showFailure } from '@/hub/show-failure';

import { jobsOptions, useExplorerOf } from './explorer-queries';
import type { Job, JobKind } from './provider';
import { useStartedJobsStore } from './started-jobs';

export function useRetry(deviceId: string) {
  const { changes } = useExplorerOf(deviceId);
  const queryClient = useQueryClient();
  const follow = useStartedJobsStore((state) => state.follow);
  const { queryKey } = jobsOptions(deviceId, changes);
  const retry = changes?.retry;
  if (!retry) return undefined;

  return async (job: Job, undoes: JobKind | undefined): Promise<boolean> => {
    try {
      const again = await retry(deviceId, job.id);
      const updatedAt = queryClient.getQueryState(queryKey)?.dataUpdatedAt;
      queryClient.setQueryData(
        queryKey,
        (jobs) => jobs?.map((one) => (one.id === job.id ? again : one)),
        { updatedAt },
      );
      follow(deviceId, again, undoes ? { undoes } : {});
      return true;
    } catch (error) {
      showFailure(t`It did not start again`, error);
      void queryClient.invalidateQueries({ queryKey });
      return false;
    }
  };
}
