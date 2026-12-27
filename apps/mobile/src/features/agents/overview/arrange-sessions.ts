import type { AgentSession } from '@tsynapse/api';

import { isAtWork } from '../live/in-turn';

export function isRunning(session: AgentSession): boolean {
  return isAtWork(session) || session.continues !== undefined;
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
