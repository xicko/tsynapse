import { useEffect } from 'react';
import { create } from 'zustand';

import type { JobOfDevice } from './explorer-queries';
import { useHeldEntriesStore } from './held-entries';
import { hasEnded, hasFailed, newestFirst, undoable } from './job-words';
import type { Job } from './provider';
import { endingOf, useSeenJobsStore } from './seen-jobs';

type EndedJob =
  | { readonly as: 'failed'; readonly job: Job }
  | { readonly as: 'last'; readonly job: Job; readonly hasMore: boolean };

const urgency = { asks: 0, running: 1, waiting: 2, done: 3, failed: 3, stopped: 3 } as const;

export function runningIn(jobs: readonly JobOfDevice[]): readonly JobOfDevice[] {
  return jobs
    .filter(({ job }) => !hasEnded(job))
    .sort(({ job: one }, { job: other }) => urgency[one.state] - urgency[other.state]);
}

export function endedIn(jobs: readonly Job[], seen: readonly string[]): EndedJob | undefined {
  const isNew = (job: Job) => !seen.includes(endingOf(job));
  const [failed] = newestFirst(jobs.filter((job) => hasFailed(job) && isNew(job)));
  if (failed) return { as: 'failed', job: failed };
  const [last, ...earlier] = undoable(jobs);
  return last && { as: 'last', job: last, hasMore: earlier.length > 0 };
}

const useLinesStore = create<{ readonly shown: readonly string[] }>(() => ({ shown: [] }));

export function useTellLine(deviceId: string, isActive: boolean): void {
  useEffect(() => {
    if (!isActive) return undefined;
    useLinesStore.setState(({ shown }) => ({ shown: [...shown, deviceId] }));
    return () =>
      useLinesStore.setState(({ shown }) => ({
        shown: shown.toSpliced(shown.indexOf(deviceId), 1),
      }));
  }, [deviceId, isActive]);
}

export const hasLine = (deviceId: string): boolean =>
  useLinesStore.getState().shown.includes(deviceId);

export function lineAlreadySays(deviceId: string, job: Job, jobs: readonly Job[]): boolean {
  if (job.state !== 'done' || job.problemCount > 0) return false;
  const isHolding = useHeldEntriesStore.getState().held !== undefined;
  if (!hasLine(deviceId) || isHolding || !jobs.every(hasEnded)) return false;
  const line = endedIn(jobs, useSeenJobsStore.getState().seen);
  return line?.as === 'last' && line.job.id === job.id;
}
