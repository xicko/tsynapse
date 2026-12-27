import { act, renderHook } from '@testing-library/react-native';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { PropsWithChildren } from 'react';

import { createGate } from '@/testing/gate';

import { useSingleMutation } from './use-single-mutation';

function openPage(mutationFn: (text: string) => Promise<string>) {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { gcTime: 0 } } });
  return renderHook(() => useSingleMutation({ mutationKey: ['send'], mutationFn }), {
    wrapper: ({ children }: PropsWithChildren) => (
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    ),
  });
}

test('a second press does nothing, and the first one tells its end after the page is gone', async () => {
  const slow = createGate();
  const send = jest.fn(async (text: string) => {
    await slow.pass();
    return `${text} arrived`;
  });
  const { result, unmount } = openPage(send);
  let first: Promise<string> | undefined;
  let second: Promise<string> | undefined;
  act(() => {
    first = result.current.mutateOnce('Hello');
    second = result.current.mutateOnce('Hello');
  });
  expect(second).toBeUndefined();
  unmount();
  slow.open();
  await expect(first).resolves.toBe('Hello arrived');
  expect(send).toHaveBeenCalledTimes(1);
});
