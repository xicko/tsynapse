import type { AgentEvent, AgentForkLink, AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';

import { isRunning } from '../overview/arrange-sessions';
import { isOffered, useSessionProvider } from '../use-providers';

import { finishedAnswers } from './fork-points';

type AnswerForks = {
  readonly sessionId: string;
  readonly points: ReadonlySet<number>;
  readonly made: readonly AgentForkLink[];
};

const Forks = createContext<AnswerForks | undefined>(undefined);

const none: readonly AgentForkLink[] = [];

function useForkPoints(session: AgentSession, events: readonly AgentEvent[]): ReadonlySet<number> {
  const provider = useSessionProvider(session);
  const { newest, placed } = finishedAnswers(events);
  const isOver = !isRunning(session) && (events.at(-1)?.sequence ?? 0) >= session.lastSequence;
  if (session.worktree?.removed) return new Set();
  return new Set([
    ...(isOffered(provider, 'fork_earlier') ? placed : []),
    ...(isOffered(provider, 'fork') && isOver && newest !== undefined ? [newest] : []),
  ]);
}

type AnswerForksOfProps = {
  readonly session: AgentSession;
  readonly events: readonly AgentEvent[];
  readonly children: ReactNode;
};

export function AnswerForksOf({ session, events, children }: AnswerForksOfProps) {
  const points = useForkPoints(session, events);
  return (
    <Forks value={{ sessionId: session.id, points, made: session.forks ?? none }}>{children}</Forks>
  );
}

export function useAnswerForks(sequence: number | undefined) {
  const forks = use(Forks);
  if (!forks || sequence === undefined) return undefined;
  const { sessionId, points, made } = forks;
  return {
    sessionId,
    sequence,
    canGoOn: points.has(sequence),
    made: made.filter((link) => link.sequence === sequence),
  };
}
