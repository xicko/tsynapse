import type { AgentSession } from '@tsynapse/api';

const running: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working', 'waiting']);

export function isRunning(session: AgentSession): boolean {
  return running.has(session.state) || session.continues !== undefined;
}

export function isOpinion({ begunBy }: AgentSession): boolean {
  return begunBy === 'opinion';
}

export function isPinned({ pinned, kept }: AgentSession): boolean {
  return pinned ?? kept ?? false;
}

export function hasEnded(session: AgentSession): boolean {
  return (session.state === 'stopped' || session.state === 'failed') && !session.continues;
}
