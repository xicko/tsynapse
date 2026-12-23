import type { MutationKey, MutationOptions, QueryClient } from '@tanstack/react-query';

type KeyedMutation<Data> = MutationOptions<Data> & {
  readonly mutationKey: MutationKey;
};

export function runMutation<Data>(queryClient: QueryClient, options: KeyedMutation<Data>): void {
  if (queryClient.isMutating({ mutationKey: options.mutationKey, exact: true }) > 0) return;
  const mutation = queryClient.getMutationCache().build(queryClient, options);
  mutation.execute(undefined).catch(() => undefined);
}
