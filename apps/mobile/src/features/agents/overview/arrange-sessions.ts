import type { AgentSession } from '@tsynapse/api';

import { hasNews, type Seen } from './seen-store';

const running: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working', 'waiting']);

export type ArrangedSessions = {
  readonly running: readonly AgentSession[];
  readonly news: readonly AgentSession[];
  readonly earlier: readonly AgentSession[];
};

export function isRunning(session: AgentSession): boolean {
  return running.has(session.state);
}

export function hasEnded(session: AgentSession): boolean {
  return session.state === 'stopped' || session.state === 'failed';
}

function newestOfEach(sessions: readonly AgentSession[]): readonly AgentSession[] {
  const byId = new Map<string, AgentSession>();
  for (const session of sessions) {
    const known = byId.get(session.id);
    if (!known || Date.parse(session.updatedAt) > Date.parse(known.updatedAt)) {
      byId.set(session.id, session);
    }
  }
  return [...byId.values()].sort((left, right) => (left.id < right.id ? 1 : -1));
}

export function arrangeSessions(
  sessions: readonly AgentSession[],
  seen: Seen | undefined,
): ArrangedSessions {
  const all = newestOfEach(sessions);
  const resting = all.filter((session) => !isRunning(session));
  return {
    running: all.filter(isRunning),
    news: resting.filter((session) => hasNews(session, seen)),
    earlier: resting.filter((session) => !hasNews(session, seen)),
  };
}
