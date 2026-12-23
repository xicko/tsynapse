import type { MutationOptions } from '@tanstack/react-query';

import { isLoopback } from '@/hub/address';
import { isWorthRetrying } from '@/hub/failure';
import type { HubSession } from '@/hub/hub-session';

const longestPause = 10_000;

type ChangeOptions<Data, Variables> = Omit<
  MutationOptions<Data, Error, Variables>,
  'meta' | 'networkMode' | 'retry' | 'retryDelay'
>;

export function waitForHub<Data, Variables>(
  { hubUrl, isOver }: HubSession,
  options: ChangeOptions<Data, Variables>,
): MutationOptions<Data, Error, Variables> {
  return {
    ...options,
    meta: { waitsForHub: true },
    networkMode: isLoopback(hubUrl) ? 'always' : 'online',
    retry: (_, error) => !isOver() && isWorthRetrying(error),
    retryDelay: (failures) => Math.min(1_000 * 2 ** failures, longestPause),
    onError: (...failure) => (isOver() ? undefined : options.onError?.(...failure)),
  };
}
