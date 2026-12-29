import type { AgentEvent, AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';

import { isRunning } from '../overview/arrange-sessions';
import { isOffered, useSessionProvider } from '../use-providers';

import { partOf } from './forgotten';

type Rewinds = { readonly session: AgentSession; readonly isOffered: boolean };

const SessionRewinds = createContext<Rewinds | undefined>(undefined);

type RewindsOfProps = { readonly session: AgentSession; readonly children: ReactNode };

export function RewindsOf({ session, children }: RewindsOfProps) {
  const provider = useSessionProvider(session);
  const offered = isOffered(provider, 'rewind') && !session.worktree?.removed;
  return <SessionRewinds value={{ session, isOffered: offered }}>{children}</SessionRewinds>;
}

export function useRewindTo({ rewindable, sequence }: AgentEvent) {
  const rewinds = use(SessionRewinds);
  if (!rewinds?.isOffered || !rewindable) return undefined;
  const { session } = rewinds;
  if (partOf(session.rewound ?? [], sequence)) return undefined;
  const { background = 0, helpers = 0 } = session;
  return { sessionId: session.id, mayGoBack: !isRunning(session) && background + helpers === 0 };
}
