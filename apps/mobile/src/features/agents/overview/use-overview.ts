import type { AgentApproval } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';
import { loadMore } from '@/queries/load-more';

import { useWaitingApprovals } from '../approvals/approval-queries';

import { arrangeSessions, type ArrangedSessions } from './arrange-sessions';
import { useNewestSessions, useRunningSessions } from './overview-queries';
import { useSeenStore } from './seen-store';

export type Overview = ArrangedSessions & { readonly approvals: readonly AgentApproval[] };

export function useOverview() {
  const { hubUrl } = useHub();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const approvals = useWaitingApprovals();
  const running = useRunningSessions();
  const newest = useNewestSessions();

  const queries = [approvals, running, newest];
  const settled = queries.every(({ data, error }) => data !== undefined || error !== null);
  const anyLoaded = queries.some(({ data }) => data !== undefined);
  const data: Overview | undefined =
    settled && anyLoaded
      ? {
          approvals: approvals.data ?? [],
          ...arrangeSessions([...(running.data ?? []), ...(newest.data ?? [])], seen),
        }
      : undefined;
  const refetch = () => Promise.all(queries.map((query) => query.refetch()));
  const query = {
    data,
    error: approvals.error ?? running.error ?? (newest.isFetchNextPageError ? null : newest.error),
    refetch,
  };
  return { query, newest, loadNextPage: () => void loadMore(newest) };
}
