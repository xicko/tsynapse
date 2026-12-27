import type { AnswerResult } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { notificationKeys } from './keys';

type Answer = {
  readonly key: string;
  readonly body: { readonly text: string } | { readonly button: string };
};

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
