import { t } from '@lingui/core/macro';
import { History, RotateCw, Square, Undo2, X } from '@tamagui/lucide-icons';
import { Button, IconButton, ProgressBar, QuietButton, Reveal } from '@tsynapse/ui';
import { use, useState } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { showFailure } from '@/hub/show-failure';
import { HasKeyboard } from '@/navigation/details/side';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';
import { useLate } from '@/time/use-late';
import { useNow } from '@/time/use-now';

import { BottomLine } from './bottom-line';
import { useArrivingJobs, useExplorerOf, useJobs, type JobOfDevice } from './explorer-queries';
import { useHeldEntriesStore } from './held-entries';
import { nameOfHost } from './host-name';
import { hostIn, useHosts } from './hosts';
import {
  kindUndoneBy,
  percentOf,
  progressOf,
  runningTitle,
  whatFailed,
  whatItDid,
  whenAndWhat,
} from './job-words';
import type { Job, JobKind } from './provider';
import { endingOf, useSeenJobsStore } from './seen-jobs';
import { endedIn, runningIn, useTellLine } from './shown-job';
import { useRetry } from './use-retry';
import { useUndo } from './use-undo';

const quickWork = 700;

function useWay({ deviceId, job }: JobOfDevice, shownOn: string): string | undefined {
  const { hosts } = useHosts();
  if (!job.toDeviceId) return undefined;
  const arrives = deviceId !== shownOn;
  const host = hostIn(hosts, arrives ? deviceId : job.toDeviceId);
  if (!host) return undefined;
  const name = nameOfHost(host);
  return arrives ? t`From ${name}` : t`To ${name}`;
}

type OneJobProps = {
  readonly one: JobOfDevice;
  readonly shownOn: string;
  readonly others: number;
};

function OneJob({ one, shownOn, others }: OneJobProps) {
  const { deviceId, job } = one;
  const way = useWay(one, shownOn);
  const { changes } = useExplorerOf(deviceId);
  const { refetch } = useJobs(deviceId);
  const { id, question } = job;
  const stop = () =>
    void changes?.stop(deviceId, id).then(
      () => refetch(),
      (error: unknown) => showFailure(t`It was not stopped`, error),
    );
  const more = others > 0 ? t`${others} more after this` : undefined;
  return (
    <BottomLine
      title={question ? t`“${{ name: question.name }}” is there already` : runningTitle(job)}
      detail={[...(question ? [way, progressOf(job)] : [progressOf(job), way]), more]
        .filter(Boolean)
        .join(' · ')}
      below={<ProgressBar thin label={runningTitle(job)} percent={percentOf(job)} />}
    >
      {question ? (
        <Button
          onPress={() => void openSheet('taken-name-sheet', { deviceId, jobId: id, question })}
        >{t`Choose`}</Button>
      ) : null}
      <IconButton label={t`Stop`} icon={Square} onPress={stop} />
    </BottomLine>
  );
}

type FailedJobProps = {
  readonly deviceId: string;
  readonly job: Job;
  readonly undoes: JobKind | undefined;
};

function FailedJob({ deviceId, job, undoes }: FailedJobProps) {
  const retry = useRetry(deviceId);
  const see = useSeenJobsStore((state) => state.see);
  const [isGoing, setIsGoing] = useState(false);
  const { title, reason } = whatFailed(job, undoes);
  const tryAgain = () => {
    setIsGoing(true);
    void retry?.(job, undoes).then(() => setIsGoing(false));
  };
  return (
    <BottomLine title={title} detail={reason} lines={3}>
      {job.canRetry && retry ? (
        <QuietButton icon={RotateCw} busy={isGoing} onPress={tryAgain}>
          {t`Try again`}
        </QuietButton>
      ) : null}
      <IconButton label={t`Close`} icon={X} onPress={() => see(job)} />
    </BottomLine>
  );
}

type LastJobProps = { readonly deviceId: string; readonly job: Job; readonly hasMore: boolean };

function LastJob({ deviceId, job, hasMore }: LastJobProps) {
  const undo = useUndo(deviceId);
  const now = useNow();
  const [isGoing, setIsGoing] = useState(false);
  const takeBack = () => {
    setIsGoing(true);
    void undo(job).then(() => setIsGoing(false));
  };
  return (
    <BottomLine title={whatItDid(job)} detail={whenAndWhat(job, now)}>
      {hasMore ? (
        <IconButton
          label={t`Everything that can be undone`}
          icon={History}
          onPress={() => void openSheet('undo-sheet', { deviceId })}
        />
      ) : null}
      <QuietButton icon={Undo2} busy={isGoing} onPress={takeBack}>
        {t`Undo`}
      </QuietButton>
    </BottomLine>
  );
}

export function JobLine({ deviceId }: { readonly deviceId: string }) {
  const isActive = use(HasKeyboard);
  const { data, error, refetch, isLoading } = useJobs(deviceId);
  useTellMissing(
    { data, error, refetch, isLoading, holdsPage: false },
    t`what is being copied or moved`,
  );
  const arriving = useArrivingJobs(deviceId);
  const jobs = error ? [] : (data ?? []);
  const running = runningIn([...jobs.map((job) => ({ deviceId, job })), ...arriving]);
  const isShown = use(PageIsShown);
  useTellLine(deviceId, isActive && isShown && !error && runningIn(arriving).length === 0);
  const [first] = running;
  const lasting = useLate(first?.job.id, first ? quickWork : 0);
  const isHolding = useHeldEntriesStore(({ held }) => held !== undefined);
  const seen = useSeenJobsStore((state) => state.seen);
  const ended = isHolding ? undefined : endedIn(jobs, seen);
  const line =
    first && lasting === first.job.id ? (
      <OneJob one={first} shownOn={deviceId} others={running.length - 1} />
    ) : ended?.as === 'failed' ? (
      <FailedJob
        key={endingOf(ended.job)}
        deviceId={deviceId}
        job={ended.job}
        undoes={kindUndoneBy(ended.job, jobs)}
      />
    ) : ended ? (
      <LastJob key={ended.job.id} deviceId={deviceId} job={ended.job} hasMore={ended.hasMore} />
    ) : null;
  return (
    <Reveal open={isActive && line !== null} follows>
      {line}
    </Reveal>
  );
}
