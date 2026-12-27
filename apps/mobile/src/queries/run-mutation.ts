import type { MutationOptions, QueryClient } from '@tanstack/react-query';

import { toldElsewhere } from '@/hub/let-pass';

type KeyedMutation<Data> = MutationOptions<Data> &
  Required<Pick<MutationOptions<Data>, 'mutationKey' | 'onError'>>;

export function runMutation<Data>(queryClient: QueryClient, options: KeyedMutation<Data>): void {
  if (queryClient.isMutating({ mutationKey: options.mutationKey, exact: true }) > 0) return;
  const mutation = queryClient.getMutationCache().build(queryClient, options);
  mutation.execute(undefined).catch(toldElsewhere);
}
