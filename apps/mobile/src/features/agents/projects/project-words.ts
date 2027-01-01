import { plural } from '@lingui/core/macro';
import type { AgentProject, AgentSession } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';

import { isRunning } from '../overview/arrange-sessions';
import { sessionName } from '../session-name';

export const longestName = 200;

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

export const isLoneSession = ({ kind }: Pick<AgentProject, 'kind'>): boolean => kind === 'session';

export const hasWorkers = ({ workers }: Pick<AgentProject, 'workers'>): boolean =>
  workers.total > 0;

export function hasOthers({ workers, others }: Pick<AgentProject, 'workers' | 'others'>): boolean {
  return workers.total + others.total > 0;
}

export const agentsIn = ({ manager, workers, others }: AgentProject): number =>
  workers.total + others.total + (manager ? 1 : 0);

export function isProjectRunning({ manager, workers, others }: AgentProject): boolean {
  return (manager !== undefined && isRunning(manager)) || workers.atWork + others.atWork > 0;
}

export function crewText({ workers, others }: Pick<AgentProject, 'workers' | 'others'>): string {
  const more = others.total;
  if (workers.total === 0) {
    return more > 0 ? plural(more, { one: '# more agent', other: '# more agents' }) : '';
  }
  return more > 0
    ? plural(workers.total, { one: `# worker, ${more} more`, other: `# workers, ${more} more` })
    : plural(workers.total, { one: '# worker', other: '# workers' });
}

export function workingText({ workers, others }: Pick<AgentProject, 'workers' | 'others'>) {
  if (workers.atWork > 0) {
    return plural(workers.atWork, { one: '# worker at work', other: '# workers at work' });
  }
  if (others.atWork > 0) {
    return plural(others.atWork, { one: '# more agent at work', other: '# more agents at work' });
  }
  return undefined;
}

export function projectOf(session: AgentSession): AgentProject {
  return {
    id: session.id,
    kind: 'session',
    name: sessionName(session),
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
