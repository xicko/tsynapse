import type { AgentApproval } from '@tsynapse/api';

import { useHubMissing } from '@/events/connection-watch';
import { useHub } from '@/hub/hub-session';
import { loadMore } from '@/queries/load-more';

import { useWaitingApprovals } from '../approvals/approval-queries';

import { arrangeSessions, type ArrangedSessions } from './arrange-sessions';
import { useRecentSessions, useRunningSessions } from './overview-queries';
import { useSeenStore } from './seen-store';
import { useLastingError } from './use-lasting-error';

export type Overview = ArrangedSessions & { readonly approvals: readonly AgentApproval[] };

export function useOverview() {
  const { hubUrl } = useHub();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const approvals = useWaitingApprovals();
  const running = useRunningSessions();
  const recent = useRecentSessions();
  const approvalsError = useLastingError(approvals);
  const runningError = useLastingError(running);
  const recentError = useLastingError(recent);

  const queries = [approvals, running, recent];
  const missing = useHubMissing();
  const settled =
    missing ||
    queries.every(({ data, errorUpdateCount }) => data !== undefined || errorUpdateCount > 0);
  const anyLoaded = queries.some(({ data }) => data !== undefined);
  const data: Overview | undefined =
    settled && anyLoaded
      ? {
          approvals: approvals.data ?? [],
          ...arrangeSessions([...(running.data ?? []), ...(recent.data ?? [])], seen),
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
