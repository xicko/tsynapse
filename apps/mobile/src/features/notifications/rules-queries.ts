import type { CreateNotificationRuleInputBody } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { useLateFailure } from '@/components/use-late-failure';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';
import { useSingleMutation } from '@/queries/use-single-mutation';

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

export function useDeleteRule(ruleId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const reportLateFailure = useLateFailure('Rule not deleted');
  return useSingleMutation({
    mutationKey: notificationKeys.removeRule(ruleId),
    mutationFn: () =>
      ignoreMissing(api.DELETE('/notification-rules/{ruleId}', { params: { path: { ruleId } } })),
    onError: reportLateFailure,
    onSettled: () => queryClient.invalidateQueries({ queryKey: notificationKeys.rules }),
  });
}
