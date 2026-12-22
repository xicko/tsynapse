import {
  useIsMutating,
  useMutation,
  useQueryClient,
  type MutationKey,
  type UseMutationOptions,
} from '@tanstack/react-query';

type SingleMutationOptions<Data, Variables> = UseMutationOptions<Data, Error, Variables> & {
  readonly mutationKey: MutationKey;
};

export function useSingleMutation<Data, Variables>(
  options: SingleMutationOptions<Data, Variables>,
) {
  const queryClient = useQueryClient();
  const mutation = useMutation(options);
  const same = { mutationKey: options.mutationKey, exact: true };
  const isPending = useIsMutating(same) > 0;
  const mutate: typeof mutation.mutate = (...request) => {
    if (queryClient.isMutating(same) === 0) mutation.mutate(...request);
  };
  return { ...mutation, mutate, isPending };
}
