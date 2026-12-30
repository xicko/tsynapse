import { useQueryClient } from '@tanstack/react-query';

import { showFailure } from '@/hub/show-failure';

import { jobsOptions, useExplorerOf } from './explorer-queries';
import { notUndone } from './job-words';
import type { Job } from './provider';
import { useStartedJobsStore } from './started-jobs';

export function useUndo(deviceId: string) {
  const { changes } = useExplorerOf(deviceId);
  const queryClient = useQueryClient();
  const follow = useStartedJobsStore((state) => state.follow);
  const { queryKey } = jobsOptions(deviceId, changes);

  return async (job: Job): Promise<boolean> => {
    if (!changes) return false;
    try {
      const back = await changes.undo(deviceId, job.id);
      const updatedAt = queryClient.getQueryState(queryKey)?.dataUpdatedAt;
      queryClient.setQueryData(
        queryKey,
        (jobs) => jobs?.map((one) => (one.id === job.id ? { ...one, canUndo: false } : one)),
        { updatedAt },
      );
      follow(deviceId, back, { undoes: job.kind });
      return true;
    } catch (error) {
      showFailure(notUndone(job.kind), error);
      void queryClient.invalidateQueries({ queryKey });
      return false;
    }
  };
}
