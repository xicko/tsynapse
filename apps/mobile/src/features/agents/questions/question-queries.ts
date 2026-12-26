import type { AgentSession } from '@tsynapse/api';
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions, type Pages } from '@/queries/pages';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

import { useAnswererStore, type Answerer } from './answerer-store';

const checkInterval = 15_000;
const choicesLastFor = 30_000;

const onlyQuestions = ({ pages }: Pages<AgentSession>) =>
  pages.flatMap(({ items }) => items).filter(({ question }) => question === true);

export function useQuestions(enabled = true) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.questions,
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-sessions', {
            params: { query: { question: true, order: 'updated', cursor } },
            signal,
          }),
        ),
    }),
    select: onlyQuestions,
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useAnswerer(): Answerer | undefined {
  const { hubUrl } = useHub();
  return useAnswererStore(({ byHub }) => byHub[hubUrl]);
}

export function useQuestionChoices() {
  const { api } = useHub();
  const { nodeId, provider } = useAnswerer() ?? {};
  return useQuery({
    queryKey: agentKeys.questionChoicesWith(nodeId, provider),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-question-choices', { params: { query: { nodeId, provider } }, signal }),
      ),
    placeholderData: keepPreviousData,
    gcTime: choicesLastFor,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}
