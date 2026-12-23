import { Bot, Clock, File, Pencil, SquareTerminal, Zap } from '@tamagui/lucide-icons';
import { router } from 'expo-router';

import { sessionHref } from '@/features/agents/agent-routes';
import { folderName, providerName } from '@/features/agents/names';
import { useRecentSessions } from '@/features/agents/overview/overview-queries';
import { revealHidden } from '@/features/agents/text/plain-text';
import { useComputers } from '@/features/agents/use-computers';
import { formatBytes } from '@/features/files/file-facts';
import { useFiles } from '@/features/files/files-queries';
import { openFile } from '@/features/files/use-file-menu';
import { kindLabel } from '@/features/jobs/job-text';
import { useJobRunner, useJobs } from '@/features/jobs/jobs-queries';
import { editJob, isRunning, openJob } from '@/features/jobs/use-job-menu';
import { newestFirst } from '@/features/terminals/hosts';
import { useTerminals } from '@/features/terminals/terminals-queries';
import { openOnTab } from '@/navigation/places';
import { clockTime, shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { Entry } from './entry';
import type { Part } from './part';

const inOneLine = (...facts: readonly string[]) => facts.filter(Boolean).join(' · ');

export function useSessionEntries(): Part {
  const { data = [], isPending, isError } = useRecentSessions();
  const computers = useComputers();
  const entries = data.map(({ id, title, nodeId, directory, provider }): Entry => ({
    id: `session ${id}`,
    kind: 'Agent',
    label: revealHidden(title),
    detail: inOneLine(computers.nameOf(nodeId), folderName(directory), providerName(provider)),
    icon: Bot,
    run: () => router.push(sessionHref(id)),
  }));
  return { entries, isPending, isError };
}

export function useTerminalEntries(): Part {
  const { data = [], isPending, isError } = useTerminals(false);
  const computers = useComputers();
  const now = useNow();
  const entries = newestFirst(data).map(({ id, nodeId, directory, createdAt }): Entry => ({
    id: `terminal ${id}`,
    kind: 'Terminal',
    label: `Terminal on ${computers.nameOf(nodeId)}`,
    detail: inOneLine(
      `since ${clockTime(createdAt, now)}`,
      directory ? revealHidden(directory) : '',
    ),
    icon: SquareTerminal,
    run: () => openOnTab({ pathname: '/terminal', params: { id } }),
  }));
  return { entries, isPending, isError };
}

export function useJobEntries(): Part {
  const { data = [], isPending, isError } = useJobs();
  const runNow = useJobRunner();
  const entries = data.flatMap((job): readonly Entry[] => [
    {
      id: `job ${job.id}`,
      kind: 'Schedule',
      label: job.name,
      detail: kindLabel(job.kind),
      icon: Clock,
      run: () => openJob(job),
    },
    {
      id: `run ${job.id}`,
      kind: 'Action',
      label: `Run ${job.name} now`,
      icon: Zap,
      blocked: isRunning(job) ? 'It is running' : undefined,
      staysHere: true,
      run: () => runNow(job),
    },
    {
      id: `edit ${job.id}`,
      kind: 'Action',
      label: `Edit ${job.name}`,
      icon: Pencil,
      run: () => editJob(job),
    },
  ]);
  return { entries, isPending, isError };
}

export function useFileEntries(search: string): Part {
  const { data = [], isPending, isError } = useFiles(search);
  const now = useNow();
  const entries = data.map((file): Entry => {
    const { id, name, sizeBytes, createdAt } = file;
    return {
      id: `file ${id}`,
      kind: 'File',
      label: name,
      detail: inOneLine(formatBytes(sizeBytes), shortTime(createdAt, now)),
      icon: File,
      run: () => openFile(file),
    };
  });
  return { entries, isPending, isError };
}
