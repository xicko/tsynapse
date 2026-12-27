import { t } from '@lingui/core/macro';
import type { Api, CreateRuleInputBody, Rule, UpdateRuleInputBody } from '@tsynapse/api';
import {
  queryOptions,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';

import { useRemoval, useRemoved, withoutRemoved } from '@/changes/removals';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { listedItems, pagedQueryOptions, withoutItem, type Pages } from '@/queries/pages';
import { withRows } from '@/queries/with-data';

import { ruleKeys } from './keys';

const pageSize = 100;

function refreshRules(queryClient: QueryClient): void {
  void queryClient.invalidateQueries({ queryKey: ruleKeys.all });
}

export function useRules() {
  const { api } = useHub();
  const removed = useRemoved(ruleKeys.remove);
  const query = useInfiniteQuery(
    pagedQueryOptions({
      queryKey: ruleKeys.list,
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/rules', { params: { query: { limit: pageSize, cursor } }, signal })),
    }),
  );
  return withRows(query, withoutRemoved(query.data, removed));
}

function knownRule(queryClient: QueryClient, ruleId: string): Rule | undefined {
  const lists = queryClient.getQueriesData<Pages<Rule>>({ queryKey: ruleKeys.list });
  return listedItems(lists).find(({ id }) => id === ruleId);
}

const ruleOptions = (api: Api, ruleId: string) =>
  queryOptions({
    queryKey: ruleKeys.detail(ruleId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/rules/{ruleId}', { params: { path: { ruleId } }, signal })),
  });

export function useRule(ruleId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    ...ruleOptions(api, ruleId),
    initialData: () => knownRule(queryClient, ruleId),
    initialDataUpdatedAt: 0,
  });
}

export function useRuleRuns(ruleId: string) {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions({
      queryKey: ruleKeys.runs(ruleId),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/rules/{ruleId}/runs', {
            params: { path: { ruleId }, query: { cursor } },
            signal,
          }),
        ),
    }),
  );
}

export function useCreateRule() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateRuleInputBody) => unwrap(api.POST('/rules', { body })),
    onSettled: () => refreshRules(queryClient),
  });
}

export function useChangeRule(ruleId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateRuleInputBody) =>
      unwrap(api.PATCH('/rules/{ruleId}', { params: { path: { ruleId } }, body })),
    onSuccess: (rule) => queryClient.setQueryData(ruleOptions(api, ruleId).queryKey, rule),
    onSettled: () => refreshRules(queryClient),
  });
}

export function useRuleSwitch({ id, name, enabled }: Pick<Rule, 'id' | 'name' | 'enabled'>) {
  const { mutateAsync, isPending, variables } = useChangeRule(id);
  const shown = isPending ? (variables.enabled ?? enabled) : enabled;
  return {
    enabled: shown,
    saving: isPending,
    toggle: () =>
      void mutateAsync({ enabled: !shown }).catch((error: unknown) =>
        showFailure(t`${name} was not changed`, error),
      ),
  };
}

export function useDeleteRule({ id: ruleId, name }: Pick<Rule, 'id' | 'name'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const remove = useRemoval({
    mutationKey: ruleKeys.remove,
    mutationFn: () =>
      ignoreMissing(api.DELETE('/rules/{ruleId}', { params: { path: { ruleId } } })),
    onSuccess: async () => {
      await queryClient.cancelQueries({ queryKey: ruleKeys.list });
      queryClient.setQueriesData({ queryKey: ruleKeys.list }, withoutItem(ruleId));
    },
    onError: (error) => showFailure(t`${name} was not deleted`, error),
    onSettled: () => refreshRules(queryClient),
  });
  return () => remove(ruleId, t`${name} deleted`);
}

export function useRuleTrial(ruleId: string) {
  const { api } = useHub();
  return useMutation({
    mutationFn: () => unwrap(api.POST('/rules/{ruleId}/trials', { params: { path: { ruleId } } })),
  });
}
