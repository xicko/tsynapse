import { create } from 'zustand';

import type { Job } from './provider';

export type StartedJob = {
  readonly deviceId: string;
  readonly job: Job;
  readonly bringsBack: boolean;
  readonly startedAt: number;
};

type StartedJobsState = {
  readonly started: readonly StartedJob[];
  readonly follow: (deviceId: string, job: Job, bringsBack?: boolean) => void;
  readonly forget: (jobId: string) => void;
};

export const useStartedJobsStore = create<StartedJobsState>((set) => ({
  started: [],
  follow: (deviceId, job, bringsBack = false) =>
    set(({ started }) => ({
      started: [...started, { deviceId, job, bringsBack, startedAt: Date.now() }],
    })),
  forget: (jobId) =>
    set(({ started }) => ({ started: started.filter(({ job }) => job.id !== jobId) })),
}));
