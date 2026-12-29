import { t } from '@lingui/core/macro';
import type { AgentTemplate, AgentTemplateContent, Api } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useRemoval, useRemoved, withoutRemoved } from '@/changes/removals';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { agentKeys } from '../../keys';

type Kept = { readonly items: readonly AgentTemplate[]; readonly known: boolean };

const olderHub: Kept = { items: [], known: false };

const templateOptions = (api: Api) =>
  queryOptions({
    queryKey: agentKeys.templates,
    queryFn: async ({ signal }): Promise<Kept> => {
      try {
        const { items } = await unwrap(api.GET('/agent-templates', { signal }));
        return { items, known: true };
      } catch (error) {
        if (isMissing(error)) return olderHub;
        throw error;
      }
    },
  });

export function useTemplates(): Kept {
  const { api } = useHub();
  const removed = useRemoved(agentKeys.removeTemplate);
  const query = useQuery(templateOptions(api));
  useTellMissing(query, t`templates`);
  const { items, known } = query.data ?? olderHub;
  return { items: withoutRemoved(items, removed) ?? [], known };
}

export function useSaveTemplate() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { queryKey } = templateOptions(api);
  return useMutation({
    mutationKey: agentKeys.saveTemplate,
    mutationFn: (body: AgentTemplateContent) => unwrap(api.POST('/agent-templates', { body })),
    onSuccess: async (saved) => {
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, (kept) => ({
        known: true,
        items: [...(kept?.items ?? []).filter(({ id }) => id !== saved.id), saved].sort(
          (left, right) => left.name.localeCompare(right.name),
        ),
      }));
    },
    onSettled: () => void queryClient.invalidateQueries({ queryKey }),
  });
}

export function useDeleteTemplate(): (template: AgentTemplate) => void {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { queryKey } = templateOptions(api);
  const remove = useRemoval({
    mutationKey: agentKeys.removeTemplate,
    mutationFn: (templateId: string) =>
      ignoreMissing(
        api.DELETE('/agent-templates/{templateId}', { params: { path: { templateId } } }),
      ),
    onSuccess: async (_, templateId) => {
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(
        queryKey,
        (kept) => kept && { ...kept, items: kept.items.filter(({ id }) => id !== templateId) },
      );
    },
    onError: (error) => showFailure(t`The template was not deleted`, error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey }),
  });
  return ({ id, name }) => remove(id, t`${name} deleted`);
}
