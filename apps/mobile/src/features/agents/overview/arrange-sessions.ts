import type { AgentSession } from '@tsynapse/api';

import { hasNews, type Seen } from './seen-store';

const running: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working', 'waiting']);

export type ListedSession = { readonly session: AgentSession; readonly news: boolean };

export type ArrangedSessions = {
  readonly pinned: readonly ListedSession[];
  readonly still: readonly AgentSession[];
  readonly running: readonly AgentSession[];
  readonly news: readonly AgentSession[];
  readonly earlier: readonly AgentSession[];
};

export function isRunning(session: AgentSession): boolean {
  return running.has(session.state) || session.continues !== undefined;
}

export function isPinned({ pinned, kept }: AgentSession): boolean {
  return pinned ?? kept ?? false;
}

export function hasEnded(session: AgentSession): boolean {
  return (session.state === 'stopped' || session.state === 'failed') && !session.continues;
}

function newestOfEach(sessions: readonly AgentSession[]): readonly AgentSession[] {
  const byId = new Map<string, AgentSession>();
  for (const session of sessions) {
    const known = byId.get(session.id);
    if (!known || Date.parse(session.updatedAt) > Date.parse(known.updatedAt)) {
      byId.set(session.id, session);
    }
  }
  return [...byId.values()];
}

function lastStartedFirst(left: AgentSession, right: AgentSession): number {
  return left.id < right.id ? 1 : -1;
}

function lastChangedFirst(left: AgentSession, right: AgentSession): number {
  return Date.parse(right.updatedAt) - Date.parse(left.updatedAt) || lastStartedFirst(left, right);
}

export type Reading = { readonly sessionId: string; readonly news: boolean };

export function arrangeSessions(
  sessions: readonly AgentSession[],
  seen: Seen | undefined,
  reading?: Reading,
  standsStill: (session: AgentSession) => boolean = () => false,
): ArrangedSessions {
  const isNews = (session: AgentSession) =>
    session.id === reading?.sessionId ? reading.news : hasNews(session, seen);
  const listed = newestOfEach(sessions).filter(({ archived }) => archived !== true);
  const pinned = listed.filter(isPinned).sort(lastStartedFirst);
  const all = listed.filter((session) => !isPinned(session));
  const resting = all.filter((session) => !isRunning(session)).sort(lastChangedFirst);
  const active = all.filter(isRunning).sort(lastStartedFirst);
  return {
    pinned: pinned.map((session) => ({
      session,
      news: !isRunning(session) && isNews(session),
    })),
    still: active.filter(standsStill),
    running: active.filter((session) => !standsStill(session)),
    news: resting.filter(isNews),
    earlier: resting.filter((session) => !isNews(session)),
  };
}
