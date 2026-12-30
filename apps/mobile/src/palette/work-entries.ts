import { t } from '@lingui/core/macro';
import {
  Bot,
  Clock,
  File,
  Folder,
  FolderGit2,
  Pencil,
  SquareTerminal,
  Zap,
} from '@tamagui/lucide-icons';

import { revealHidden } from '@/components/plain-text';
import { providerName, workplaceName } from '@/features/agents/names';
import { openProject, openSession } from '@/features/agents/open-agent';
import { useRecentSessions } from '@/features/agents/overview/overview-queries';
import { useProjects } from '@/features/agents/projects/project-queries';
import { isLoneSession } from '@/features/agents/projects/project-words';
import { useComputers } from '@/features/agents/use-computers';
import { groupCount } from '@/features/files/entry-text';
import { nameOf } from '@/features/files/file-entries';
import { formatBytes } from '@/features/files/file-facts';
import { useFiles } from '@/features/files/files-queries';
import { openEntry } from '@/features/files/use-entry-menu';
import { iconOf, isCommand } from '@/features/jobs/commands';
import { kindLabel } from '@/features/jobs/job-text';
import { useJobRunner, useJobs } from '@/features/jobs/jobs-queries';
import { canRun } from '@/features/jobs/prompt-text';
import { editJob, isRunning, openJob } from '@/features/jobs/use-job-menu';
import { newestFirst } from '@/features/terminals/hosts';
import { useTerminals } from '@/features/terminals/terminals-queries';
import { openOnTab } from '@/navigation/places';
import { clockTime, shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { sessionName } from '@/features/agents/session-name';

import type { Entry } from './entry';
import type { Part } from './part';

const inOneLine = (...facts: readonly string[]) => facts.filter(Boolean).join(' · ');

const runNowText = (job: string) => t`Run ${job} now`;
const editText = (job: string) => t`Edit ${job}`;

export function useProjectEntries(): Part {
  const { data, isPending, isError } = useProjects();
  const computers = useComputers();
  const entries = (data ?? [])
    .filter((project) => !isLoneSession(project))
    .map(({ id, name, manager, computers: used }): Entry => ({
      id: `project ${id}`,
      kind: 'Project',
      label: revealHidden(name),
      detail: used.map(({ nodeId }) => computers.nameOf(nodeId)).join(', '),
      icon: FolderGit2,
      run: () => (manager ? openSession(manager.id) : openProject(id)),
    }));
  return { entries, isPending, isError };
}

export function useSessionEntries(): Part {
  const { data = [], isPending, isError } = useRecentSessions();
  const computers = useComputers();
  const entries = data.map((session): Entry => ({
    id: `session ${session.id}`,
    kind: 'Agent',
    label: sessionName(session),
    detail: inOneLine(
      computers.nameOf(session.nodeId),
      workplaceName(session),
      providerName(session.provider),
    ),
    icon: Bot,
    run: () => openSession(session.id),
  }));
  return { entries, isPending, isError };
}

export function useTerminalEntries(): Part {
  const { data = [], isPending, isError } = useTerminals(false);
  const computers = useComputers();
  const now = useNow();
  const entries = newestFirst(data).map(({ id, nodeId, directory, createdAt }): Entry => {
    const computer = computers.nameOf(nodeId);
    const time = clockTime(createdAt, now);
    return {
      id: `terminal ${id}`,
      kind: 'Terminal',
      label: t`Terminal on ${computer}`,
      detail: inOneLine(t`since ${time}`, directory ? revealHidden(directory) : ''),
      icon: SquareTerminal,
      run: () => openOnTab({ pathname: '/terminal', params: { id } }),
    };
  });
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
      icon: isCommand(job) ? iconOf(job.parameters.command) : Clock,
      run: () => openJob(job),
    },
    ...(canRun(job)
      ? [
          {
            id: `run ${job.id}`,
            kind: 'Action' as const,
            label: runNowText(job.name),
            icon: Zap,
            blocked: isRunning(job) ? t`It is running` : undefined,
            staysHere: true,
            run: () => void runNow(job),
          },
        ]
      : []),
    {
      id: `edit ${job.id}`,
      kind: 'Action',
      label: editText(job.name),
      icon: Pencil,
      run: () => editJob(job),
    },
  ]);
  return { entries, isPending, isError };
}

export function useFileEntries(search: string): Part {
  const { data = [], isPending, isError } = useFiles(search);
  const now = useNow();
  const entries = data.map((stored): Entry => {
    const { sizeBytes, createdAt } = 'group' in stored ? stored.group : stored.file;
    const count = 'group' in stored ? groupCount(stored.group) : '';
    return {
      id: `file ${stored.id}`,
      kind: 'File',
      label: nameOf(stored),
      detail: inOneLine(count, formatBytes(sizeBytes), shortTime(createdAt, now)),
      icon: 'group' in stored ? Folder : File,
      run: () => openEntry(stored.id),
    };
  });
  return { entries, isPending, isError };
}
