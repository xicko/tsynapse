import { useInfiniteQuery, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { sessionOptions } from '../sessions/session-options';

const keptFor = 60_000;

export const shortestSearch = 2;

export function useConversationsOn(nodeId: string, words: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.conversationsOn(nodeId, words),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-conversations', { params: { query: { nodeId, query: words } }, signal }),
      ),
    staleTime: 'static',
    gcTime: keptFor,
    retry: false,
  });
}

export type ConversationPlace = {
  readonly nodeId: string;
  readonly conversationId: string;
  readonly at?: number | undefined;
};

type PartWanted = { readonly before?: number; readonly from?: number };

export function useConversation({ nodeId, conversationId, at }: ConversationPlace) {
  const { api } = useHub();
  const first: PartWanted = at === undefined ? {} : { from: at };
  return useInfiniteQuery({
    queryKey: agentKeys.conversation(nodeId, conversationId, at),
    queryFn: ({ pageParam, signal }) =>
      unwrap(
        api.GET('/agent-conversations/{conversationId}', {
          params: { path: { conversationId }, query: { nodeId, ...pageParam } },
          signal,
        }),
      ),
    initialPageParam: first,
    getPreviousPageParam: ({ before }): PartWanted | undefined =>
      before === undefined ? undefined : { before },
    getNextPageParam: ({ from }): PartWanted | undefined =>
      from === undefined ? undefined : { from },
    staleTime: 'static',
    gcTime: keptFor,
  });
}

type FirstMessage = { readonly prompt: string; readonly key: string };

export function useGoOn(nodeId: string, conversationId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.goOnWith(nodeId, conversationId),
    mutationFn: ({ prompt, key }: FirstMessage) =>
      unwrap(
        api.POST('/agent-conversations/{conversationId}/sessions', {
          params: { path: { conversationId }, header: { 'Idempotency-Key': key } },
          body: { nodeId, prompt },
        }),
      ),
    onSuccess: (made) =>
      queryClient.setQueryData(sessionOptions(api, made.id).queryKey, made, { updatedAt: 0 }),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: agentKeys.sessions }),
  });
}
