import { useItemsOf } from '@/queries/items-of';
import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { useKeptAnswers, useWaitingApprovals } from './approvals/approval-queries';
import { useLoadLimits } from './load/limit-queries';
import { paused } from './load/limit-words';
import { standstillOf } from './standstill';
import { useComputers } from './use-computers';

export function useStandstill() {
  const computers = useComputers();
  const { data: limits } = useLoadLimits();
  const kept = useItemsOf(useKeptAnswers(), t`requests of agents`);
  const waiting = useItemsOf(useWaitingApprovals(), t`requests of agents`);
  const isAnswered = ({ id, state }: AgentSession) =>
    state === 'waiting' &&
    kept.some(({ sessionId }) => sessionId === id) &&
    !waiting.some(({ sessionId }) => sessionId === id);
  const isPaused = (nodeId: string) =>
    limits?.items.some((limit) => limit.nodeId === nodeId && limit.percent === paused) ?? false;
  return {
    isPaused,
    standstillOf: (session: AgentSession, now: number) =>
      isAnswered(session)
        ? t`Answered, waits for its computer`
        : standstillOf(session, computers.get(session.nodeId), now, isPaused(session.nodeId)),
  };
}
