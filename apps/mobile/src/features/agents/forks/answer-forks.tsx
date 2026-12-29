import type { AgentEvent, AgentForkLink, AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';

import { isRunning } from '../overview/arrange-sessions';
import { partOf } from '../rewind/forgotten';
import { isOffered, useSessionProvider } from '../use-providers';

import { finishedAnswers } from './fork-points';
import type { Answer } from './fork-queries';

type AnswerForks = {
  readonly sessionId: string;
  readonly points: ReadonlySet<number>;
  readonly newest: number | undefined;
  readonly made: readonly AgentForkLink[];
};

export type AnswerPlace = Answer & { readonly canGoOn: boolean; readonly isNewest: boolean };

const Forks = createContext<AnswerForks | undefined>(undefined);

const none: readonly AgentForkLink[] = [];

function useForkPoints(
  session: AgentSession,
  events: readonly AgentEvent[],
): Pick<AnswerForks, 'points' | 'newest'> {
  const provider = useSessionProvider(session);
  const { newest, placed } = finishedAnswers(
    events.filter(({ sequence }) => !partOf(session.rewound ?? [], sequence)),
  );
  const isOver = !isRunning(session) && (events.at(-1)?.sequence ?? 0) >= session.lastSequence;
  if (session.worktree?.removed) return { points: new Set(), newest: undefined };
  const points = new Set([
    ...(isOffered(provider, 'fork_earlier') ? placed : []),
    ...(isOffered(provider, 'fork') && isOver && newest !== undefined ? [newest] : []),
  ]);
  return { points, newest: isOver ? newest : undefined };
}

type AnswerForksOfProps = {
  readonly session: AgentSession;
  readonly events: readonly AgentEvent[];
  readonly children: ReactNode;
};

export function AnswerForksOf({ session, events, children }: AnswerForksOfProps) {
  const { points, newest } = useForkPoints(session, events);
  return (
    <Forks value={{ sessionId: session.id, points, newest, made: session.forks ?? none }}>
      {children}
    </Forks>
  );
}

export function useAnswerForks(sequence: number | undefined) {
  const forks = use(Forks);
  if (!forks || sequence === undefined) return undefined;
  const { sessionId, points, newest, made } = forks;
  return {
    sessionId,
    sequence,
    canGoOn: points.has(sequence),
    isNewest: sequence === newest,
    made: made.filter((link) => link.sequence === sequence),
  };
}
