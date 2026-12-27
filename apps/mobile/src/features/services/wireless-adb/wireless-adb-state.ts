import { useQuery, useQueryClient } from '@tanstack/react-query';
import { use } from 'react';
import type { RootResult, WirelessAdb } from 'tsynapse-native';

import { PageIsShown } from '@/events/shown-age';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { problemOf } from './root-results';

export const wirelessAdbKey = ['wireless-adb'];

export function useWirelessAdbState(wirelessAdb: WirelessAdb) {
  return useQuery({
    queryKey: wirelessAdbKey,
    queryFn: () => wirelessAdb.readState(),
    networkMode: 'always',
    enabled: use(PageIsShown),
    staleTime: 0,
    refetchInterval: 10_000,
  });
}

export type RootChange = Exclude<keyof WirelessAdb, 'readState' | 'openDeveloperOptions'>;

export type RootRequest = {
  readonly change: RootChange;
  readonly port: number;
};

export function useRootChange(wirelessAdb: WirelessAdb, onDone: (request: RootRequest) => void) {
  const queryClient = useQueryClient();
  const { mutate, isPending, data, isError } = useSingleMutation<RootResult, RootRequest>({
    mutationKey: ['wireless-adb-change'],
    mutationFn: ({ change, port }) => wirelessAdb[change](port),
    onSuccess: (result, request) => {
      if (result === 'done') onDone(request);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: wirelessAdbKey }),
  });
  const result = isError ? 'failed' : data;
  return { mutate, isPending, result, problem: result && problemOf(result) };
}
