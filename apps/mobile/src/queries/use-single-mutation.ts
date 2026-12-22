import {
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
  const { mutationKey } = options;
  const mutate: typeof mutation.mutate = (...request) => {
    const running = queryClient.isMutating({ mutationKey, exact: true }) > 0;
    if (!running) mutation.mutate(...request);
  };
  return { ...mutation, mutate };
}
