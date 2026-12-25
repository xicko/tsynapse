import type { AgentSession } from '@tsynapse/api';

import { useLoadLimits } from './load/limit-queries';
import { paused } from './load/limit-words';
import { standstillOf } from './standstill';
import { useComputers } from './use-computers';

export function useStandstill() {
  const computers = useComputers();
  const { data: limits } = useLoadLimits();
  const isPaused = (nodeId: string) =>
    limits?.items.some((limit) => limit.nodeId === nodeId && limit.percent === paused) ?? false;
  return {
    isPaused,
    standstillOf: (session: AgentSession, now: number) =>
      standstillOf(session, computers.get(session.nodeId), now, isPaused(session.nodeId)),
  };
}
