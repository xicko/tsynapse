import { useEffect, useState } from 'react';
import { create } from 'zustand';

import type { JobOfDevice } from './explorer-queries';
import { useHeldEntriesStore } from './held-entries';
import {
  beganAfter,
  canBeTakenBack,
  endingOf,
  hasEnded,
  hasFailed,
  newestFirst,
} from './job-words';
import type { Job } from './provider';

type EndedJob = { readonly as: 'failed' | 'last'; readonly job: Job };

type Known = readonly string[] | undefined;

const urgency = { asks: 0, running: 1, waiting: 2, done: 3, failed: 3, stopped: 3 } as const;

export function runningIn(jobs: readonly JobOfDevice[]): readonly JobOfDevice[] {
  return jobs
    .filter(({ job }) => !hasEnded(job))
    .sort(({ job: one }, { job: other }) => urgency[one.state] - urgency[other.state]);
}

export function endedIn(jobs: readonly Job[], known: Known): EndedJob | undefined {
  if (!known) return undefined;
  const news = newestFirst(jobs.filter((job) => hasEnded(job) && !known.includes(endingOf(job))));
  const [newest] = news;
  if (newest && canBeTakenBack(newest) && !hasFailed(newest)) return { as: 'last', job: newest };
  const failed = news.find((job) => hasFailed(job) && !jobs.some((one) => beganAfter(one, job)));
  return failed && { as: 'failed', job: failed };
}

const idsOf = (jobs: readonly Job[]) => jobs.map(({ id }) => id);

type Opened = {
  readonly folder: string;
  readonly ran: readonly string[];
  readonly known: Known;
};

export function useNewsSince(folder: string, jobs: readonly Job[], isRead: boolean) {
  const opens = (): Opened => ({
    folder,
    ran: idsOf(jobs.filter((job) => !hasEnded(job))),
    known: undefined,
  });
  const [opened, setOpened] = useState(opens);
  if (opened.folder !== folder) {
    setOpened(opens());
  } else if (!opened.known && isRead) {
    const before = jobs.filter((job) => hasEnded(job) && !opened.ran.includes(job.id));
    setOpened({ ...opened, known: before.map(endingOf) });
  }
  const leave = (job: Job) => {
    const over = jobs.filter((one) => one.id === job.id || (hasEnded(one) && !hasFailed(one)));
    setOpened((now) => ({ ...now, known: [...(now.known ?? []), ...over.map(endingOf)] }));
  };
  return { known: opened.known, leave };
}

type Line = { readonly deviceId: string; readonly known: Known };

const useLinesStore = create<{ readonly shown: readonly Line[] }>(() => ({ shown: [] }));

export function useTellLine(deviceId: string, known: Known, isActive: boolean): void {
  useEffect(() => {
    if (!isActive) return undefined;
    const line = { deviceId, known };
    useLinesStore.setState(({ shown }) => ({ shown: [...shown, line] }));
    return () =>
      useLinesStore.setState(({ shown }) => ({ shown: shown.filter((one) => one !== line) }));
  }, [deviceId, known, isActive]);
}

const linesOf = (deviceId: string) =>
  useLinesStore.getState().shown.filter((line) => line.deviceId === deviceId);

export const hasLine = (deviceId: string): boolean => linesOf(deviceId).length > 0;

export function lineAlreadySays(deviceId: string, job: Job, jobs: readonly Job[]): boolean {
  if (job.state !== 'done' || job.problemCount > 0) return false;
  const isHolding = useHeldEntriesStore.getState().held !== undefined;
  if (isHolding || !jobs.every(hasEnded)) return false;
  return linesOf(deviceId).some(({ known }) => endedIn(jobs, known)?.job.id === job.id);
}
