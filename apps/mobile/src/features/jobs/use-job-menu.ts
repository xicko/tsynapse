import type { Job } from '@tsynapse/api';
import { History, Pause, Pencil, Play, Trash2, Zap } from '@tamagui/lucide-icons';
import { confirm, type MenuItem } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';
import { router } from 'expo-router';

import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';

import { openLater } from '../later/open-later';

import { useDeleteJob, useJobSwitch, useRunJob } from './jobs-queries';
import { canRun, isDone } from './prompt-text';

export function openJob({ id }: Pick<Job, 'id'>): void {
  if (hasDetails()) openOnTab({ pathname: '/crons', params: { show: id } });
  else router.push({ pathname: '/jobs/[jobId]', params: { jobId: id } });
}

export const isRunning = ({ lastRun }: Pick<Job, 'lastRun'>) => lastRun?.status === 'running';

export function editJob(job: Job): void {
  if (job.kind === 'agent_prompt') openLater({ kind: 'job', job });
  else void openSheet('job-sheet', { job });
}

export function useJobActions(job: Job) {
  const { mutate, isPending } = useDeleteJob(job);
  const run = useRunJob(job);
  const askAndDelete = async (goOn?: () => void) => {
    const agreed = await confirm({
      title: `Delete ${job.name}?`,
      message: 'Its history goes too.',
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (agreed) mutate(goOn);
  };
  return {
    askAndDelete,
    deleting: isPending,
    run: () => run.mutate(),
    running: run.isPending || isRunning(job),
  };
}

export function useJobMenu(job: Job, shown = false): readonly MenuItem[] {
  const { askAndDelete, run, running } = useJobActions(job);
  const { enabled, toggle } = useJobSwitch(job);
  const blocked = running ? 'It is running' : undefined;
  return [
    { name: 'open', label: 'History', icon: History, run: () => openJob(job) },
    ...(canRun(job) ? [{ name: 'run', label: 'Run now', icon: Zap, blocked, run }] : []),
    { name: 'edit', label: 'Edit', icon: Pencil, run: () => editJob(job) },
    ...(isDone(job)
      ? []
      : [
          {
            name: 'switch',
            label: enabled ? 'Pause' : 'Turn on',
            icon: enabled ? Pause : Play,
            run: toggle,
          },
        ]),
    {
      name: 'delete',
      label: 'Delete',
      icon: Trash2,
      danger: true,
      run: () => void askAndDelete(shown ? leaveShown() : undefined),
    },
  ];
}
