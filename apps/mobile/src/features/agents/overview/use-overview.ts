import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { useState } from 'react';

import { useHubMissing } from '@/events/connection-watch';
import { useHub } from '@/hub/hub-session';
import { loadMore } from '@/queries/load-more';

import { useWaitingApprovals } from '../approvals/approval-queries';
import { standstillOf } from '../standstill';
import { useComputers } from '../use-computers';

import { arrangeSessions, type ArrangedSessions, type Reading } from './arrange-sessions';
import { useRecentSessions, useRunningSessions } from './overview-queries';
import { hasNews, useSeenStore, type Seen } from './seen-store';
import { useLastingError } from './use-lasting-error';

export type Overview = ArrangedSessions & { readonly approvals: readonly AgentApproval[] };

function useReading(
  shown: string | undefined,
  sessions: readonly AgentSession[],
  seen: Seen | undefined,
): Reading | undefined {
  const [reading, setReading] = useState<Reading>();
  const session = sessions.find(({ id }) => id === shown);
  if (reading?.sessionId === session?.id) return reading;
  const next = session && { sessionId: session.id, news: hasNews(session, seen) };
  setReading(next);
  return next;
}

export function useOverview(now: number, shown?: string) {
  const { hubUrl } = useHub();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const computers = useComputers();
  const approvals = useWaitingApprovals();
  const running = useRunningSessions();
  const recent = useRecentSessions();
  const sessions = [...(running.data ?? []), ...(recent.data ?? [])];
  const reading = useReading(shown, sessions, seen);
  const approvalsError = useLastingError(approvals);
  const runningError = useLastingError(running);
  const recentError = useLastingError(recent);

  const queries = [approvals, running, recent];
  const missing = useHubMissing();
  const settled =
    missing ||
    [running, recent].every(
      ({ data, errorUpdateCount }) => data !== undefined || errorUpdateCount > 0,
    );
  const anyLoaded = queries.some(({ data }) => data !== undefined);
  const data: Overview | undefined =
    settled && anyLoaded
      ? {
          approvals: approvals.data ?? [],
          ...arrangeSessions(
            sessions,
            seen,
            reading,
            (session) => standstillOf(session, computers.get(session.nodeId), now) !== undefined,
          ),
        }
      : undefined;
  const refetch = () => Promise.all(queries.map((query) => query.refetch()));
  const lastingError =
    approvalsError ?? runningError ?? (recent.isFetchNextPageError ? null : recentError);
  const currentError = approvals.error ?? running.error ?? recent.error;
  const query = {
    data,
    error: anyLoaded ? lastingError : currentError,
    dataUpdatedAt: recent.dataUpdatedAt,
    refetch,
  };
  return { query, recent, loadNextPage: () => void loadMore(recent) };
}
