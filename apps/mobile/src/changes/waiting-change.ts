import type { MutationKey, MutationOptions } from '@tanstack/react-query';

import { isLoopback } from '@/hub/address';
import { isWorthRetrying } from '@/hub/failure';
import type { HubSession } from '@/hub/hub-session';

const longestPause = 10_000;

export const untilHubAnswers = ({ hubUrl, isOver }: Pick<HubSession, 'hubUrl' | 'isOver'>) => ({
  networkMode: isLoopback(hubUrl) ? ('always' as const) : ('online' as const),
  retry: (_: number, error: Error) => !isOver() && isWorthRetrying(error),
  retryDelay: (failures: number) => Math.min(1_000 * 2 ** failures, longestPause),
});

type Keyed = { readonly mutationKey: MutationKey };

type ChangeOptions<Data, Variables> = Omit<
  MutationOptions<Data, Error, Variables>,
  'meta' | 'networkMode' | 'retry' | 'retryDelay'
> &
  Keyed;

export function waitForHub<Data, Variables>(
  session: HubSession,
  options: ChangeOptions<Data, Variables>,
): MutationOptions<Data, Error, Variables> & Keyed {
  return {
    ...options,
    meta: { waitsForHub: true },
    ...untilHubAnswers(session),
    onError: (...failure) => (session.isOver() ? undefined : options.onError?.(...failure)),
  };
}
