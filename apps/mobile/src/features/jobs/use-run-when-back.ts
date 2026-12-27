import type { Job } from '@tsynapse/api';

import { useNode } from '../nodes/nodes-queries';

import { agreesToRun } from './agrees-to-run';
import { useRunJob } from './jobs-queries';
import { canRun } from './prompt-text';

const usualHours = 24;

export function useRunWhenBack(job: Job) {
  const { command } = job.parameters;
  const isBack = useNode(command?.nodeId ?? '')?.connected === true;
  const hours = command?.waitHours ?? usualHours;
  const { mutate, isPending } = useRunJob(job, hours);
  return {
    offered: job.lastRun?.computerAway === true && !isBack && canRun(job),
    hours,
    starting: isPending,
    start: async () => {
      if (await agreesToRun(job)) mutate();
    },
  };
}
