import type { AgentProject, AgentSession } from '@tsynapse/api';

import { isRunning } from '../overview/arrange-sessions';
import { revealHidden } from '../text/plain-text';

const fence = /```\w*/g;
const link = /!?\[([^\]]*)\]\([^)]*\)/g;
const marks = /(^|\s)(#{1,6}|[-*+>]|\d+\.)\s+/g;
const emphasis = /\*\*|__|`/g;
const spaces = /\s+/g;

export function withoutMarks(markdown: string): string {
  return revealHidden(
    markdown
      .replace(fence, ' ')
      .replace(link, '$1')
      .replace(marks, ' ')
      .replace(emphasis, '')
      .replace(spaces, ' ')
      .trim(),
  );
}

export const countOf = (count: number, one: string, many = `${one}s`): string =>
  `${count} ${count === 1 ? one : many}`;

export const isLoneSession = ({ kind }: Pick<AgentProject, 'kind'>): boolean => kind === 'session';

export function hasOthers({ workers, others }: Pick<AgentProject, 'workers' | 'others'>): boolean {
  return workers.total + others.total > 0;
}

export function isProjectRunning({ manager, workers, others }: AgentProject): boolean {
  return (manager !== undefined && isRunning(manager)) || workers.atWork + others.atWork > 0;
}

export function crewText({ workers, others }: Pick<AgentProject, 'workers' | 'others'>): string {
  if (workers.total === 0) return others.total > 0 ? countOf(others.total, 'more agent') : '';
  const crew = countOf(workers.total, 'worker');
  return others.total > 0 ? `${crew}, ${others.total} more` : crew;
}

export function workingText({ workers, others }: Pick<AgentProject, 'workers' | 'others'>) {
  if (workers.atWork > 0) return `${countOf(workers.atWork, 'worker')} at work`;
  if (others.atWork > 0) return `${countOf(others.atWork, 'more agent')} at work`;
  return undefined;
}

export function projectOf(session: AgentSession): AgentProject {
  return {
    id: session.id,
    kind: 'session',
    name: session.title,
    manager: session,
    workers: { total: 0, atWork: 0 },
    others: { total: 0, atWork: 0 },
    updatedAt: session.updatedAt,
    computers: [
      {
        nodeId: session.nodeId,
        folders: [session.directory],
        agents: 1,
        atWork: isRunning(session) ? 1 : 0,
        updatedAt: session.updatedAt,
      },
    ],
  };
}
