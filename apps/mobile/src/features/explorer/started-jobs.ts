import { create } from 'zustand';

import type { Source } from './held-entries';
import type { Job, JobKind } from './provider';
import { endingOf } from './seen-jobs';

const mostTold = 100;

type AboutJob = {
  readonly undoes?: JobKind;
  readonly source?: Source | undefined;
};

export type StartedJob = AboutJob & {
  readonly deviceId: string;
  readonly job: Job;
  readonly startedAt: number;
  readonly touchedAt: number;
};

type StartedJobsState = {
  readonly started: readonly StartedJob[];
  readonly told: readonly string[];
  readonly follow: (deviceId: string, job: Job, about?: AboutJob) => void;
  readonly touch: (jobId: string) => void;
  readonly forget: (jobId: string) => void;
  readonly markTold: (job: Job) => void;
};

export const useStartedJobsStore = create<StartedJobsState>((set) => ({
  started: [],
  told: [],
  follow: (deviceId, job, about) => {
    const startedAt = Date.now();
    const one = { ...about, deviceId, job, startedAt, touchedAt: startedAt };
    set(({ started }) => ({ started: [...started, one] }));
  },
  touch: (jobId) =>
    set(({ started }) => ({
      started: started.map((one) =>
        one.job.id === jobId ? { ...one, touchedAt: Date.now() } : one,
      ),
    })),
  forget: (jobId) =>
    set(({ started }) => ({ started: started.filter(({ job }) => job.id !== jobId) })),
  markTold: (job) => set(({ told }) => ({ told: [endingOf(job), ...told].slice(0, mostTold) })),
}));
