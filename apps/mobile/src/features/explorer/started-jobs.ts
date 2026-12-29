import { create } from 'zustand';

import type { Job } from './provider';

export type StartedJob = {
  readonly deviceId: string;
  readonly job: Job;
  readonly bringsBack: boolean;
  readonly startedAt: number;
  readonly touchedAt: number;
};

type StartedJobsState = {
  readonly started: readonly StartedJob[];
  readonly follow: (deviceId: string, job: Job, bringsBack?: boolean) => void;
  readonly touch: (jobId: string) => void;
  readonly forget: (jobId: string) => void;
};

export const useStartedJobsStore = create<StartedJobsState>((set) => ({
  started: [],
  follow: (deviceId, job, bringsBack = false) => {
    const startedAt = Date.now();
    const one = { deviceId, job, bringsBack, startedAt, touchedAt: startedAt };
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
}));
