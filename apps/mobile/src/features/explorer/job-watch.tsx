import { t } from '@lingui/core/macro';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import { isWorthRetrying } from '@/hub/failure';
import { openSheet } from '@/sheets/open-sheet';

import { jobsOptions, readAgain, useExplorerOf } from './explorer-queries';
import { useHeldEntriesStore } from './held-entries';
import { endOf, hasEnded, lookEvery } from './job-words';
import type { Job } from './provider';
import { joined } from './spot';
import { useStartedJobsStore, type StartedJob } from './started-jobs';
import { useUndo } from './use-undo';

const whileAway = 10_000;

function useJobNow({ deviceId, job, startedAt }: StartedJob) {
  const { changes } = useExplorerOf(deviceId);
  const { data, error, dataUpdatedAt } = useQuery({
    ...jobsOptions(deviceId, changes),
    staleTime: 0,
    refetchInterval: ({ state }) => (state.error ? whileAway : lookEvery(deviceId)),
    enabled: !hasEnded(job),
  });
  const isNew = data !== undefined && dataUpdatedAt > startedAt;
  const now = isNew ? data.find(({ id }) => id === job.id) : job;
  const isRefused = error !== null && !isWorthRetrying(error);
  return { now: now ?? job, isLost: now === undefined || isRefused };
}

const stillLooks = 10_000;
const withoutPlace: readonly string[] = ['no-origin', 'gone'];

function useWayOn({ deviceId, undoes, source }: StartedJob) {
  const undo = useUndo(deviceId);
  const hold = useHeldEntriesStore((state) => state.hold);
  return (job: Job) => {
    const names = job.problems
      .filter(({ code }) => job.kind === 'restore' && withoutPlace.includes(code))
      .map(({ path }) => path);
    if (source && names.length > 0) {
      const { placeId, path } = source.from;
      const items = names.map((name) => ({ placeId, path: joined(path, name) }));
      const name = names.length === 1 ? names[0] : undefined;
      const moveThem = () =>
        hold({ ...source, wanted: { items }, count: names.length, name, moves: true });
      return { label: t`Move`, onPress: moveThem };
    }
    return job.canUndo && !undoes ? { label: t`Undo`, onPress: () => void undo(job) } : undefined;
  };
}

function WatchedJob({ started }: { readonly started: StartedJob }) {
  const { deviceId, job, undoes, touchedAt } = started;
  const queryClient = useQueryClient();
  const forget = useStartedJobsStore((state) => state.forget);
  const wayOn = useWayOn(started);
  const { now, isLost } = useJobNow(started);
  const isOver = isLost || hasEnded(now);

  const tell = (ended: Job) => {
    const action = wayOn(ended);
    showToast({ ...endOf(ended, undoes), ...(action ? { action } : {}) });
  };
  const conclude = useEffectEvent(() => {
    forget(job.id);
    void readAgain(queryClient, deviceId);
    if (job.toDeviceId) void readAgain(queryClient, job.toDeviceId);
    if (!isLost) tell(now);
  });
  useEffect(() => {
    if (isOver) conclude();
  }, [isOver]);

  const question = isOver ? undefined : now.question;
  const ask = useEffectEvent(() => {
    if (!question) return;
    const choose = () => void openSheet('taken-name-sheet', { deviceId, jobId: job.id, question });
    if (Date.now() - touchedAt < stillLooks) {
      choose();
      return;
    }
    const { name } = question;
    showToast({
      title: t`“${name}” is there already`,
      tone: 'warning',
      action: { label: t`Choose`, onPress: choose },
    });
  });
  const asked = question && [now.doneFiles, question.name].join(' ');
  useEffect(() => ask(), [asked]);
  return null;
}

export function JobWatch() {
  const started = useStartedJobsStore((state) => state.started);
  return started.map((one) => <WatchedJob key={one.job.id} started={one} />);
}
