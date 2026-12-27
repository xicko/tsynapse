import { t } from '@lingui/core/macro';
import type { AgentSkill, AgentSkillList, Api } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub, type HubSession } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { withData } from '@/queries/with-data';

import { agentKeys } from '../keys';

const saveLimit = 20_000;

type SkillChoice = {
  readonly nodeId: string;
  readonly enabled: Readonly<Record<string, boolean>>;
};

export type ShownSkill = AgentSkill & { readonly unsaved: boolean; readonly waits: boolean };

export type ShownSkills = Omit<AgentSkillList, 'items'> & { readonly items: readonly ShownSkill[] };

const skillsOptions = (api: Api, nodeId: string) =>
  queryOptions({
    queryKey: agentKeys.skillsOf(nodeId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-skills', { params: { query: { nodeId } }, signal })),
  });

export function useSkills(nodeId: string) {
  const { api } = useHub();
  const query = useQuery(skillsOptions(api, nodeId));
  const changes = usePendingChanges<SkillChoice>(agentKeys.chooseSkills);
  const chosen = new Map(
    changes
      .filter(({ values }) => values.nodeId === nodeId)
      .flatMap(({ values, waits }) =>
        Object.entries(values.enabled).map(([id, enabled]) => [id, { enabled, waits }] as const),
      ),
  );
  const data: ShownSkills | undefined = query.data && {
    ...query.data,
    items: query.data.items.map((skill) => {
      const change = skill.leftOut ? undefined : chosen.get(skill.id);
      return {
        ...skill,
        enabled: change?.enabled ?? skill.enabled,
        unsaved: change !== undefined,
        waits: change?.waits ?? false,
      };
    }),
  };
  return withData(query, data);
}

export function skillChoice(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: agentKeys.chooseSkills,
    scope: { id: 'agent-skills' },
    mutationFn: ({ nodeId, enabled }: SkillChoice) =>
      api.PATCH('/agent-skills', {
        params: { query: { nodeId } },
        body: { enabled },
        fetch: hubFetchWithin(saveLimit),
      }),
    onSuccess: async (_, { nodeId, enabled }) => {
      const { queryKey } = skillsOptions(api, nodeId);
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(
        queryKey,
        (before) =>
          before && {
            ...before,
            items: before.items.map((skill) => ({
              ...skill,
              enabled: skill.leftOut ? false : (enabled[skill.id] ?? skill.enabled),
            })),
          },
      );
    },
    onError: (error) => showFailure(t`Not saved`, error),
    onSettled: (_, __, { nodeId }) =>
      void queryClient.invalidateQueries({ queryKey: agentKeys.skillsOf(nodeId) }),
  });
}

export function useChooseSkills() {
  return useMutation(skillChoice(useHub()));
}
