import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';

import { readAgain, readFoldersAgain, useArrivingJobs, useJobs } from './explorer-queries';
import { hasEnded } from './job-words';
import type { Job } from './provider';

const readEvery = 5_000;

const landedOf = (jobs: readonly Job[] | undefined): string | undefined =>
  jobs
    ?.filter((job) => !hasEnded(job) && job.doneFiles > 0)
    .map(({ id, doneFiles }) => `${id} ${String(doneFiles)}`)
    .join(' ');

function useReadDuringJobs(deviceId: string, own: readonly Job[] | undefined): void {
  const queryClient = useQueryClient();
  const arriving = useArrivingJobs(deviceId).map(({ job }) => job);
  const landed = [landedOf(own?.filter(({ toDeviceId }) => !toDeviceId)), landedOf(arriving)].join(
    '',
  );
  const readAt = useRef(0);
  useEffect(() => {
    if (!landed) return undefined;
    const timer = setTimeout(
      () => {
        readAt.current = Date.now();
        void readFoldersAgain(queryClient, deviceId);
      },
      Math.max(0, readAt.current + readEvery - Date.now()),
    );
    return () => clearTimeout(timer);
  }, [landed, deviceId, queryClient]);
}

export function useReadAfterJobs(deviceId: string): void {
  const queryClient = useQueryClient();
  const { data } = useJobs(deviceId);
  useReadDuringJobs(deviceId, data);
  const ended = data
    ?.filter(hasEnded)
    .map(({ id }) => id)
    .join(' ');
  const before = useRef<string>(undefined);
  useEffect(() => {
    const isNews = before.current !== undefined && ended !== undefined && ended !== before.current;
    before.current = ended ?? before.current;
    if (isNews) void readAgain(queryClient, deviceId);
  }, [ended, deviceId, queryClient]);
}
