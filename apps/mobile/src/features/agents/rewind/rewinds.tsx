import type { AgentEvent, AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';

import { isRunning } from '../overview/arrange-sessions';
import { isOffered, useAwaitsOffers, useSessionProvider } from '../use-providers';

import { partOf } from './forgotten';
import { messagesAfterAnswers, type RewindPoints } from './rewind-points';

type Rewinds = {
  readonly sessionId: string;
  readonly mayGoBack: boolean;
  readonly points: RewindPoints;
  readonly isKept: (sequence: number) => boolean;
};

const SessionRewinds = createContext<Rewinds | undefined>(undefined);

type RewindsOfProps = {
  readonly session: AgentSession;
  readonly events: readonly AgentEvent[];
  readonly children: ReactNode;
};

export function RewindsOf({ session, events, children }: RewindsOfProps) {
  const provider = useSessionProvider(session);
  const awaitsOffers = useAwaitsOffers();
  const offered = (awaitsOffers || isOffered(provider, 'rewind')) && !session.worktree?.removed;
  const { background = 0, helpers = 0, rewound = [] } = session;
  const isKept = (sequence: number) => !partOf(rewound, sequence);
  const rewinds = offered && {
    sessionId: session.id,
    mayGoBack: !awaitsOffers && !isRunning(session) && background + helpers === 0,
    points: messagesAfterAnswers(events.filter(({ sequence }) => isKept(sequence))),
    isKept,
  };
  return <SessionRewinds value={rewinds || undefined}>{children}</SessionRewinds>;
}

export function useRewindTo(message: AgentEvent) {
  const rewinds = use(SessionRewinds);
  if (!rewinds || !message.rewindable || !rewinds.isKept(message.sequence)) return undefined;
  const isBelowAnAnswer = [...rewinds.points.values()].some(
    ({ sequence }) => sequence === message.sequence,
  );
  if (isBelowAnAnswer) return undefined;
  const { sessionId, mayGoBack } = rewinds;
  return { sessionId, mayGoBack, message };
}

export function useRewindAfter(answer: number | undefined) {
  const rewinds = use(SessionRewinds);
  const message = answer === undefined ? undefined : rewinds?.points.get(answer);
  if (!rewinds || !message) return undefined;
  const { sessionId, mayGoBack } = rewinds;
  return { sessionId, mayGoBack, message };
}
