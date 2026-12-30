import { t } from '@lingui/core/macro';
import type { AgentApprovalRule, AgentApprovalRuleList, AgentWorkerRule, Api } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';

export type Allowed = AgentApprovalRule | AgentWorkerRule;

export const isOfWorkers = (rule: Allowed): rule is AgentWorkerRule => 'projectId' in rule;

const allowedIn = ({ items, workers = [] }: AgentApprovalRuleList): readonly Allowed[] => [
  ...items,
  ...workers,
];

const allowedOptions = (api: Api) =>
  queryOptions({
    queryKey: agentKeys.allowedCommands,
    queryFn: async ({ signal }) =>
      allowedIn(await unwrap(api.GET('/agent-approval-rules', { signal }))),
  });

export function useAllowedCommands() {
  const { api } = useHub();
  return useQuery(allowedOptions(api));
}

export function useAskAgain(ruleId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { queryKey } = allowedOptions(api);
  return useSingleMutation({
    mutationKey: agentKeys.askAgainAbout(ruleId),
    mutationFn: () =>
      ignoreMissing(api.DELETE('/agent-approval-rules/{ruleId}', { params: { path: { ruleId } } })),
    onSuccess: async () => {
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, (rules) => rules?.filter(({ id }) => id !== ruleId));
    },
    onError: (error) => showFailure(t`Still allowed`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}

export function useTurnOn(ruleId: string, name: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { queryKey } = allowedOptions(api);
  return useSingleMutation({
    mutationKey: agentKeys.turnOnRule(ruleId),
    mutationFn: () =>
      unwrap(api.PUT('/agent-approval-rules/{ruleId}/yes', { params: { path: { ruleId } } })),
    onError: (error) => showFailure(t`${name} still asks`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}
