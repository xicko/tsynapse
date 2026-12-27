import { t } from '@lingui/core/macro';
import type { AgentHandOverRule, AgentSession, ChangeHandOverRuleInputBody } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { agentKeys } from '../keys';
import { useProviders } from '../use-providers';

const providersLast = 5 * 60_000;

function useHandOverRules(): readonly AgentHandOverRule[] {
  const { api } = useHub();
  const query = useQuery({
    queryKey: agentKeys.handOvers,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-hand-overs', { signal })),
  });
  useTellMissing(query, t`what happens at a limit`);
  return query.data?.items ?? [];
}

export function usePossibleRules(): readonly AgentHandOverRule[] {
  const rules = useHandOverRules();
  const { data } = useProviders(providersLast);
  const installed = data?.items ?? [];
  const shareComputer = (one: string, other: string) =>
    installed.some(
      ({ name, nodeId }) =>
        name === one &&
        installed.some((beside) => beside.name === other && beside.nodeId === nodeId),
    );
  return rules.filter(
    ({ enabled, provider, target }) => enabled || shareComputer(provider, target),
  );
}

export function useSessionRule(session: AgentSession): AgentHandOverRule | undefined {
  const rule = useHandOverRules().find(({ provider }) => provider === session.provider);
  const { data } = useProviders(providersLast);
  const isThere = data?.items.some(
    ({ name, nodeId, problem }) =>
      name === rule?.target && nodeId === session.nodeId && problem === undefined,
  );
  return isThere || session.handOver?.choice ? rule : undefined;
}

export function useChangeRule(provider: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.changeHandOver(provider),
    scope: { id: `hand-over-${provider}` },
    mutationFn: (body: ChangeHandOverRuleInputBody) =>
      unwrap(api.PUT('/agent-hand-overs/{provider}', { params: { path: { provider } }, body })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: agentKeys.handOvers }),
  });
}
