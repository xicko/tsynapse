import { t } from '@lingui/core/macro';
import type { AgentTodo, AnswerTodoInputBody, Api, ChangeTodoInputBody } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { allPages } from '../all-pages';
import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const pageSize = 100;
const checkInterval = 30_000;
const answerLimit = 20_000;

type TodoState = 'open' | 'later';

const todosOptions = (api: Api, state: TodoState) =>
  queryOptions({
    queryKey: state === 'open' ? agentKeys.openTodos : agentKeys.laterTodos,
    queryFn: ({ signal }) =>
      allPages((cursor) =>
        unwrap(
          api.GET('/agent-todos', {
            params: { query: { state, limit: pageSize, cursor } },
            signal,
          }),
        ),
      ).catch((error: unknown) => {
        if (isMissing(error)) return null;
        throw error;
      }),
  });

function useTodos(state: TodoState, enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    ...todosOptions(api, state),
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useOpenTodos() {
  const query = useTodos('open', true);
  useTellMissing(query, t`what is left for you`);
  return query;
}

export const useLaterTodos = (enabled: boolean) => useTodos('later', enabled);

export type Settling =
  | { readonly how: 'answer'; readonly body: Omit<AnswerTodoInputBody, 'revision'> }
  | { readonly how: 'change'; readonly body: Omit<ChangeTodoInputBody, 'revision'> };

type SettleOptions = {
  readonly onSettled: (settling: Settling) => void;
  readonly onError: (error: unknown, settling: Settling) => void;
};

export function useSettleTodo(todo: AgentTodo, { onSettled, onError }: SettleOptions) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { id: todoId, revision } = todo;
  return useSingleMutation({
    mutationKey: agentKeys.settleTodo(todoId),
    mutationFn: (settling: Settling) => {
      const params = { path: { todoId } };
      const fetch = hubFetchWithin(answerLimit);
      return unwrap(
        settling.how === 'answer'
          ? api.POST('/agent-todos/{todoId}/answer', {
              params,
              body: { ...settling.body, revision },
              fetch,
            })
          : api.PATCH('/agent-todos/{todoId}', { params, body: { ...settling.body, revision } }),
      );
    },
    onSuccess: async (_settled, settling) => {
      await queryClient.cancelQueries({ queryKey: agentKeys.todos });
      const listed = settling.how === 'change' && settling.body.laterUntil === '';
      queryClient.setQueryData(
        todosOptions(api, listed ? 'later' : 'open').queryKey,
        (before) => before && before.filter(({ id }) => id !== todoId),
      );
      onSettled(settling);
    },
    onError,
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.todos });
      void queryClient.invalidateQueries({ queryKey: agentKeys.projects });
    },
  });
}
