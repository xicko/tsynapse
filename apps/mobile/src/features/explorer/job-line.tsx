import { t } from '@lingui/core/macro';
import { Square } from '@tamagui/lucide-icons';
import { Button, IconButton, ProgressBar, Reveal } from '@tsynapse/ui';
import { use } from 'react';

import { showFailure } from '@/hub/show-failure';
import { HasKeyboard } from '@/navigation/details/side';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';
import { useLate } from '@/time/use-late';

import { BottomLine } from './bottom-line';
import { useExplorerOf, useJobs } from './explorer-queries';
import { hasEnded, percentOf, progressOf, runningTitle } from './job-words';
import type { Job } from './provider';

const quickWork = 700;

const urgency = { asks: 0, running: 1, waiting: 2, done: 3, failed: 3, stopped: 3 } as const;

function firstOf(jobs: readonly Job[]): Job | undefined {
  return [...jobs].sort((one, other) => urgency[one.state] - urgency[other.state])[0];
}

type OneJobProps = { readonly deviceId: string; readonly job: Job; readonly others: number };

function OneJob({ deviceId, job, others }: OneJobProps) {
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
      detail={[progressOf(job), more].filter(Boolean).join(' · ')}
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

export function JobLine({ deviceId }: { readonly deviceId: string }) {
  const isActive = use(HasKeyboard);
  const { data, error, refetch, isLoading } = useJobs(deviceId);
  useTellMissing(
    { data, error, refetch, isLoading, holdsPage: false },
    t`what is being copied or moved`,
  );
  const running = error ? [] : (data ?? []).filter((job) => !hasEnded(job));
  const job = firstOf(running);
  const lasting = useLate(job?.id, job ? quickWork : 0);
  const isShown = isActive && job !== undefined && lasting === job.id;
  return (
    <Reveal open={isShown}>
      {isShown ? <OneJob deviceId={deviceId} job={job} others={running.length - 1} /> : null}
    </Reveal>
  );
}
