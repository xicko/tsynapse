import { useItemsOf } from '@/queries/items-of';
import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentPrompt, AgentSession } from '@tsynapse/api';

import { useRecentSessions } from './overview/overview-queries';
import { isOffered, useProviderAt } from './use-providers';

const lacks = {
  computer: t`This computer has no Auto.`,
  program: t`This computer has no Auto.`,
  model: t`This model has no Auto.`,
  steps: t`This computer protects dangerous steps.`,
  refused: t`Auto was not possible there last time.`,
} as const;

function lastInAuto(sessions: readonly AgentSession[], agent: AgentPrompt) {
  return sessions.find(
    ({ nodeId, provider, model, approvalPolicy }) =>
      nodeId === agent.nodeId &&
      provider === agent.provider &&
      (model ?? '') === (agent.model ?? '') &&
      approvalPolicy === 'auto',
  );
}

function reasonOf(provider: AgentProvider | undefined, last: AgentSession | undefined) {
  if (provider && !isOffered(provider, 'auto')) return 'computer';
  const reason = last?.withoutAuto;
  const wasUpdated = provider && (reason === 'computer' || reason === 'program');
  return wasUpdated ? undefined : reason;
}

export function useNoAutoAtNight(
  agent: AgentPrompt,
  session: AgentSession | undefined,
): string | undefined {
  const { nodeId, provider } = session ?? agent;
  const there = useProviderAt(nodeId && provider ? { nodeId, provider } : undefined);
  const sessions = useItemsOf(useRecentSessions(), t`recent agents`);
  if ((session ?? agent).approvalPolicy !== 'auto') return undefined;
  const reason = reasonOf(there, session ?? lastInAuto(sessions, agent));
  return reason && t`${{ lack: lacks[reason] }} It would wait for your answer at night.`;
}
