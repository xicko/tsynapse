import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import type { Job } from './provider';

const mostSeen = 100;

type SeenJobsState = {
  readonly seen: readonly string[];
  readonly see: (job: Job) => void;
};

export const endingOf = ({ id, endedAt = '' }: Job): string => `${id} ${endedAt}`;

function saved(): readonly string[] {
  try {
    const seen: unknown = JSON.parse(storage.getString(storageKeys.explorerSeenJobs) ?? '[]');
    return Array.isArray(seen) ? seen.filter((one) => typeof one === 'string') : [];
  } catch {
    return [];
  }
}

export const useSeenJobsStore = create<SeenJobsState>((set, get) => ({
  seen: saved(),
  see: (job) => {
    const seen = [endingOf(job), ...get().seen].slice(0, mostSeen);
    set({ seen });
    storage.set(storageKeys.explorerSeenJobs, JSON.stringify(seen));
  },
}));
