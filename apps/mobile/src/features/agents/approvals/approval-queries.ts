import {
  ApiError,
  type AgentAnswer,
  type AgentApproval,
  type AlwaysAllow,
  type Api,
} from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { allPages } from '../all-pages';
import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const pageSize = 100;
const answerLimit = 20_000;
const listInterval = 15_000;
const checkInterval = 10_000;

export type Decision = {
  readonly decision: 'allow' | 'deny';
  readonly reason?: string;
  readonly forSession?: true;
  readonly always?: AlwaysAllow;
  readonly answers?: readonly AgentAnswer[];
};

function firstToExpire(left: AgentApproval, right: AgentApproval): number {
  return Date.parse(left.expiresAt) - Date.parse(right.expiresAt);
}

const waitingOptions = (api: Api) =>
  queryOptions({
    queryKey: agentKeys.waitingApprovals,
    queryFn: ({ signal }) =>
      allPages((cursor) =>
        unwrap(
          api.GET('/agent-approvals', {
            params: { query: { status: 'pending', limit: pageSize, cursor } },
            signal,
          }),
        ),
      ),
  });

const approvalOptions = (api: Api, approvalId: string) =>
  queryOptions({
    queryKey: agentKeys.approval(approvalId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-approvals/{approvalId}', { params: { path: { approvalId } }, signal }),
      ),
  });

export function useWaitingApprovals() {
  const { api } = useHub();
  return useQuery({
    ...waitingOptions(api),
    select: (approvals) => [...approvals].sort(firstToExpire),
    refetchInterval: usePollingWithoutEvents(listInterval),
  });
}

export function useApproval(approvalId: string, enabled = true) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    ...approvalOptions(api, approvalId),
    initialData: () =>
      queryClient.getQueryData(waitingOptions(api).queryKey)?.find(({ id }) => id === approvalId),
    enabled,
    refetchOnMount: 'always',
    refetchInterval: ({ state }) => (state.data?.status === 'pending' ? checkInterval : false),
  });
}

export function useDecide(approvalId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.decide(approvalId),
    mutationFn: (decision: Decision) =>
      unwrap(
        api.POST('/agent-approvals/{approvalId}/decision', {
          params: { path: { approvalId } },
          body: decision,
          fetch: hubFetchWithin(answerLimit),
        }),
      ),
    onSuccess: async (decided) => {
      await queryClient.cancelQueries({ queryKey: agentKeys.approvals });
      queryClient.setQueryData(approvalOptions(api, approvalId).queryKey, decided);
    },
    onSettled: (_, __, { always }) => {
      if (always) void queryClient.invalidateQueries({ queryKey: agentKeys.allowedCommands });
      return queryClient.invalidateQueries({ queryKey: agentKeys.approvals });
    },
  });
}

export function wasAnsweredBefore(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409;
}
