import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';
import { Clock, History, Pause, Pencil, Play, Trash2, Zap } from '@tamagui/lucide-icons';
import { confirm, type MenuItem } from '@tsynapse/ui';
import { router } from 'expo-router';

import { ruleItem } from '@/features/rules/rule-start';
import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';

import { openLater } from '../later/open-later';

import { agreesToRun } from './agrees-to-run';
import { isPressed } from './commands';
import { useDeleteJob, useJobSwitch, useRunJob } from './jobs-queries';
import { canRun, isDone } from './prompt-text';
import { useRunWhenBack } from './use-run-when-back';

export function openJob({ id }: Pick<Job, 'id'>): void {
  if (hasDetails()) openOnTab({ pathname: '/crons', params: { show: id } });
  else router.push({ pathname: '/jobs/[jobId]', params: { jobId: id } });
}

export const isRunning = ({ lastRun }: Pick<Job, 'lastRun'>) =>
  lastRun?.status === 'running' && !lastRun.waitUntil;

export function editJob(job: Job): void {
  if (job.kind === 'agent_prompt') openLater({ kind: 'job', job });
  else void openSheet('job-sheet', { job });
}

export function useJobActions(job: Job) {
  const { name } = job;
  const { mutate, isPending } = useDeleteJob(job);
  const run = useRunJob(job);
  const askAndDelete = async (goOn?: () => void) => {
    const agreed = await confirm({
      title: t`Delete ${name}?`,
      message: t`Its history is deleted, too.`,
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (agreed) mutate(goOn);
  };
  return {
    askAndDelete,
    deleting: isPending,
    run: async () => {
      if (await agreesToRun(job)) run.mutate();
    },
    running: run.isPending || isRunning(job),
  };
}

export function useJobMenu(job: Job, shown = false): readonly MenuItem[] {
  const { askAndDelete, run, running } = useJobActions(job);
  const { enabled, toggle } = useJobSwitch(job);
  const whenBack = useRunWhenBack(job);
  const blocked = running ? t`It is running` : undefined;
  const runsAgain = !isDone(job) && job.waitsForYes !== true;
  const ending = job.lastRun?.status === 'failed' ? 'job-failed' : 'job-done';
  const hasNoSwitch = isDone(job) || isPressed(job) || job.waitsForYes === true;
  return [
    { name: 'open', label: t`History`, icon: History, run: () => openJob(job) },
    ...(canRun(job)
      ? [{ name: 'run', label: t`Run now`, icon: Zap, blocked, run: () => void run() }]
      : []),
    ...(whenBack.offered
      ? [
          {
            name: 'run-when-back',
            label: t`Run when it is back`,
            icon: Clock,
            blocked,
            run: () => void whenBack.start(),
          },
        ]
      : []),
    { name: 'edit', label: t`Edit`, icon: Pencil, run: () => editJob(job) },
    ...(hasNoSwitch
      ? []
      : [
          {
            name: 'switch',
            label: enabled ? t`Pause` : t`Turn on`,
            icon: enabled ? Pause : Play,
            run: toggle,
          },
        ]),
    ...(runsAgain ? [ruleItem({ trigger: ending, endedJob: job.id })] : []),
    {
      name: 'delete',
      label: t`Delete`,
      icon: Trash2,
      danger: true,
      run: () => void askAndDelete(shown ? leaveShown() : undefined),
    },
  ];
}
