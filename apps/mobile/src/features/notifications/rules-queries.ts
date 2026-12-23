import type { CreateNotificationRuleInputBody } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { notificationKeys } from './keys';

const pageSize = 100;

export type NewRule = Pick<CreateNotificationRuleInputBody, 'kind' | 'pattern' | 'deviceId'>;

export function useRules() {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: notificationKeys.rules,
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/notification-rules', {
            params: { query: { limit: pageSize, cursor } },
            signal,
          }),
        ),
    }),
    refetchOnMount: 'always',
  });
}

export function useCreateRule() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (rule: NewRule) => unwrap(api.POST('/notification-rules', { body: rule })),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: notificationKeys.rules }),
  });
}

export function ruleRemoval(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: notificationKeys.removeRule,
    mutationFn: (ruleId: string) =>
      ignoreMissing(api.DELETE('/notification-rules/{ruleId}', { params: { path: { ruleId } } })),
    onError: (error) => showFailure('Rule not deleted', error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: notificationKeys.rules }),
  });
}

export function useRemovals() {
  const removals = usePendingChanges<string>(notificationKeys.removeRule);
  const { mutate } = useMutation(ruleRemoval(useHub()));
  return { removed: new Set(removals.map(({ values }) => values)), remove: mutate };
}
