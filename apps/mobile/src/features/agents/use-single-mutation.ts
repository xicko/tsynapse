import { useMutation, type MutateOptions, type UseMutationOptions } from '@tanstack/react-query';
import { useRef } from 'react';

export function useSingleMutation<Data, Variables>(
  options: UseMutationOptions<Data, Error, Variables>,
) {
  const running = useRef(false);
  const { mutate, ...mutation } = useMutation(options);
  return {
    ...mutation,
    mutate: (variables: Variables, callbacks?: MutateOptions<Data, Error, Variables>) => {
      if (running.current) return;
      running.current = true;
      mutate(variables, {
        ...callbacks,
        onSettled: (...outcome) => {
          running.current = false;
          callbacks?.onSettled?.(...outcome);
        },
      });
    },
  };
}
