import type { AgentProject, AgentSession } from '@tsynapse/api';

import { isProjectRunning } from '../projects/project-words';

import { isPinned, isRunning } from './arrange-sessions';
import { hasNews, type Seen } from './seen-store';

export type ListedProject = { readonly project: AgentProject; readonly news: boolean };

export type ArrangedProjects = {
  readonly pinned: readonly ListedProject[];
  readonly still: readonly ListedProject[];
  readonly running: readonly ListedProject[];
  readonly news: readonly ListedProject[];
  readonly earlier: readonly ListedProject[];
};

export type Reading = { readonly sessionId: string; readonly news: boolean };

function newestOfEach(projects: readonly AgentProject[]): readonly AgentProject[] {
  const byId = new Map<string, AgentProject>();
  for (const project of projects) {
    const known = byId.get(project.id);
    if (!known || Date.parse(project.updatedAt) > Date.parse(known.updatedAt)) {
      byId.set(project.id, project);
    }
  }
  return [...byId.values()];
}

function lastStartedFirst(
  { project: left }: ListedProject,
  { project: right }: ListedProject,
): number {
  return left.id < right.id ? 1 : -1;
}

function lastChangedFirst(left: ListedProject, right: ListedProject): number {
  return (
    Date.parse(right.project.updatedAt) - Date.parse(left.project.updatedAt) ||
    lastStartedFirst(left, right)
  );
}

function isProjectPinned({ pinned, manager }: AgentProject): boolean {
  return pinned ?? (manager !== undefined && isPinned(manager));
}

export function arrangeProjects(
  projects: readonly AgentProject[],
  seen: Seen | undefined,
  reading?: Reading,
  standsStill: (session: AgentSession) => boolean = () => false,
): ArrangedProjects {
  const isNews = ({ manager }: AgentProject) => {
    if (!manager || isRunning(manager)) return false;
    return manager.id === reading?.sessionId ? reading.news : hasNews(manager, seen);
  };
  const isStill = ({ project: { manager, workers, others } }: ListedProject) =>
    manager !== undefined && standsStill(manager) && workers.atWork + others.atWork === 0;
  const listed = newestOfEach(projects)
    .filter(({ manager }) => manager?.archived !== true)
    .map((project) => ({ project, news: isNews(project) }));
  const all = listed.filter(({ project }) => !isProjectPinned(project));
  const active = all.filter(({ project }) => isProjectRunning(project)).sort(lastStartedFirst);
  const resting = all.filter(({ project }) => !isProjectRunning(project)).sort(lastChangedFirst);
  return {
    pinned: listed.filter(({ project }) => isProjectPinned(project)).sort(lastStartedFirst),
    still: active.filter(isStill),
    running: active.filter((item) => !isStill(item)),
    news: resting.filter(({ news }) => news),
    earlier: resting.filter(({ news }) => !news),
  };
}
