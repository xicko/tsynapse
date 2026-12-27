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
import { hubTooOld } from '@/hub/needs-update';
import { hasUnknownProperty } from '@/hub/unknown-property';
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

const isAnswered = ({ keptAnswer }: AgentApproval) => keptAnswer !== undefined;

function usePendingApprovals(select: (approvals: readonly AgentApproval[]) => AgentApproval[]) {
  const { api } = useHub();
  return useQuery({
    ...waitingOptions(api),
    select,
    refetchInterval: usePollingWithoutEvents(listInterval),
  });
}

const unanswered = (approvals: readonly AgentApproval[]) =>
  approvals.filter((approval) => !isAnswered(approval)).sort(firstToExpire);

const answered = (approvals: readonly AgentApproval[]) => approvals.filter(isAnswered);

export const useWaitingApprovals = () => usePendingApprovals(unanswered);

export const useKeptAnswers = () => usePendingApprovals(answered);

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

function useShowing(approvalId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return {
    onSuccess: async (changed: AgentApproval) => {
      await queryClient.cancelQueries({ queryKey: agentKeys.approvals });
      queryClient.setQueryData(approvalOptions(api, approvalId).queryKey, changed);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: agentKeys.approvals }),
  };
}

function explainOlderHub(error: unknown): never {
  if (!hasUnknownProperty(error)) throw error;
  throw new ApiError(422, { type: 'about:blank', detail: hubTooOld });
}

export function useDecide(approvalId: string, isAway: boolean) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const showing = useShowing(approvalId);
  return useSingleMutation({
    mutationKey: agentKeys.decide(approvalId),
    mutationFn: (decision: Decision) =>
      unwrap(
        api.POST('/agent-approvals/{approvalId}/decision', {
          params: { path: { approvalId } },
          body: isAway ? { ...decision, keep: true } : decision,
          fetch: hubFetchWithin(answerLimit),
        }),
      ).catch(explainOlderHub),
    ...showing,
    onSettled: (_, __, { always }) => {
      if (always) void queryClient.invalidateQueries({ queryKey: agentKeys.allowedCommands });
      return showing.onSettled();
    },
  });
}

export function useTakeBackAnswer(approvalId: string) {
  const { api } = useHub();
  return useSingleMutation({
    mutationKey: agentKeys.takeBackAnswer(approvalId),
    mutationFn: () =>
      unwrap(
        api.DELETE('/agent-approvals/{approvalId}/decision', {
          params: { path: { approvalId } },
          fetch: hubFetchWithin(answerLimit),
        }),
      ),
    ...useShowing(approvalId),
  });
}

export function wasAnsweredBefore(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409;
}
