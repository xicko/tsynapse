import { t } from '@lingui/core/macro';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import { isWorthRetrying } from '@/hub/failure';
import { showFailure } from '@/hub/show-failure';

import { explorerKeys, readAgain, useExplorerOf } from './explorer-queries';
import { endOf, hasEnded } from './job-words';
import type { Job } from './provider';
import { useStartedJobsStore, type StartedJob } from './started-jobs';

const askEvery = 1_000;
const whileAway = 10_000;

function useJobNow({ deviceId, job, startedAt }: StartedJob) {
  const { changes } = useExplorerOf(deviceId);
  const { data, error, dataUpdatedAt } = useQuery({
    queryKey: explorerKeys.jobs(deviceId),
    queryFn: ({ signal }) => changes?.jobs(deviceId, signal) ?? [],
    staleTime: 0,
    refetchInterval: ({ state }) => (state.error ? whileAway : askEvery),
    enabled: !hasEnded(job),
  });
  const isNew = data !== undefined && dataUpdatedAt > startedAt;
  const now = isNew ? data.find(({ id }) => id === job.id) : job;
  const isRefused = error !== null && !isWorthRetrying(error);
  return { now: now ?? job, isLost: now === undefined || isRefused };
}

function WatchedJob({ started }: { readonly started: StartedJob }) {
  const { deviceId, job, bringsBack } = started;
  const queryClient = useQueryClient();
  const { changes } = useExplorerOf(deviceId);
  const follow = useStartedJobsStore((state) => state.follow);
  const forget = useStartedJobsStore((state) => state.forget);
  const { now, isLost } = useJobNow(started);
  const isOver = isLost || hasEnded(now);

  const bringBack = () =>
    void changes?.undo(deviceId, job.id).then(
      (back) => follow(deviceId, back, true),
      (error: unknown) => showFailure(t`Nothing was brought back`, error),
    );
  const tell = ({ canUndo, ...ended }: Job) => {
    const end = endOf({ canUndo, ...ended }, bringsBack);
    if (!end) return;
    const undo = canUndo && !bringsBack;
    showToast({ ...end, ...(undo ? { action: { label: t`Undo`, onPress: bringBack } } : {}) });
  };
  const conclude = useEffectEvent(() => {
    forget(job.id);
    void readAgain(queryClient, deviceId);
    if (!isLost) tell(now);
  });
  useEffect(() => {
    if (isOver) conclude();
  }, [isOver]);
  return null;
}

export function JobWatch() {
  const started = useStartedJobsStore((state) => state.started);
  return started.map((one) => <WatchedJob key={one.job.id} started={one} />);
}
