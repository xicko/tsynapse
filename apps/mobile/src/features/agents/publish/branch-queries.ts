import type { AgentSession, AgentSessionBranch } from '@tsynapse/api';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { whoIsOlder } from '../changes/change-queries';
import { agentKeys } from '../keys';
import { isRunning } from '../overview/arrange-sessions';

const whileItMoves = 30_000;
const whileItRests = 60_000;

const canBeSetUp: ReadonlySet<AgentSessionBranch['pullRequestUnknown']> = new Set([
  'no_program',
  'signed_out',
  'unreachable',
]);

function askAgainAfter(session: AgentSession, branch: AgentSessionBranch | undefined) {
  const { pullRequest, pullRequestUnknown } = branch ?? {};
  if (isRunning(session) || (pullRequest && pullRequest.checks.running > 0)) return whileItMoves;
  return pullRequest?.state === 'open' || canBeSetUp.has(pullRequestUnknown) ? whileItRests : false;
}

export function useSessionBranch(session: AgentSession) {
  const { api } = useHub();
  const { id: sessionId, state } = session;
  return useQuery({
    queryKey: agentKeys.branchOf(sessionId, state),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/branch', { params: { path: { sessionId } }, signal }),
      ),
    placeholderData: keepPreviousData,
    enabled: use(PageIsShown),
    refetchInterval: ({ state: { data, error } }) =>
      whoIsOlder(error) ? false : askAgainAfter(session, data),
    staleTime: 0,
    retry: false,
  });
}
