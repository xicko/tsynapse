import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { showFailure } from '@/hub/show-failure';

import { readAgain, useExplorerOf } from './explorer-queries';
import type { Source } from './held-entries';
import { nothingDone } from './job-words';
import type { JobWish } from './provider';
import { useStartedJobsStore } from './started-jobs';
import { codeOf, inASentence } from './troubles';

export function useStartJob(deviceId: string) {
  const { changes } = useExplorerOf(deviceId);
  const queryClient = useQueryClient();
  const follow = useStartedJobsStore((state) => state.follow);

  return async (job: JobWish, source?: Source): Promise<boolean> => {
    if (!changes) return false;
    try {
      follow(deviceId, await changes.start({ deviceId, ...job }), { source });
      return true;
    } catch (error) {
      if (codeOf(error) !== 'stale') {
        showFailure(nothingDone(job.kind), inASentence(error));
        return false;
      }
      void readAgain(queryClient, deviceId);
      showToast({
        title: t`This folder has changed`,
        message: t`Look at it, then select again.`,
        tone: 'warning',
      });
      return false;
    }
  };
}
