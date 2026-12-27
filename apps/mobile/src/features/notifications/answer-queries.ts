import type { AnswerResult, Chat } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { notificationKeys } from './keys';

type Answer = {
  readonly key: string;
  readonly body: { readonly text: string } | { readonly button: string };
};

export function useChat(notificationId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: notificationKeys.chat(notificationId),
    queryFn: ({ signal }): Promise<Chat> =>
      unwrap(
        api.GET('/notifications/{notificationId}/chat', {
          params: { path: { notificationId } },
          signal,
        }),
      ),
  });
}

export function useAnswer(notificationId: string) {
  const { api } = useHub();
  return useSingleMutation({
    mutationKey: notificationKeys.answer(notificationId),
    mutationFn: ({ key, body }: Answer): Promise<AnswerResult> =>
      unwrap(
        api.POST('/notifications/{notificationId}/answers', {
          params: { path: { notificationId }, header: { 'Idempotency-Key': key } },
          body,
        }),
      ),
  });
}
