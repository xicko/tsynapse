import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { RootResult, WirelessAdb } from 'tsynapse-native';

import { useSingleMutation } from '@/queries/use-single-mutation';

import { problemOf } from './root-results';

const stateKey = ['wireless-adb'];

export function useWirelessAdbState(wirelessAdb: WirelessAdb) {
  return useQuery({
    queryKey: stateKey,
    queryFn: () => wirelessAdb.readState(),
    networkMode: 'always',
    staleTime: 0,
    refetchInterval: 10_000,
  });
}

export type RootChange = 'open' | 'close' | 'keepAfterRestart' | 'forgetAfterRestart';

export function useRootChange(wirelessAdb: WirelessAdb, onDone: (change: RootChange) => void) {
  const queryClient = useQueryClient();
  const { mutate, isPending, data, isError } = useSingleMutation<RootResult, RootChange>({
    mutationKey: ['wireless-adb-change'],
    mutationFn: (change) => wirelessAdb[change](),
    onSuccess: (result, change) => {
      if (result === 'done') onDone(change);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: stateKey }),
  });
  const result = isError ? 'failed' : data;
  return { mutate, isPending, result, problem: result && problemOf(result) };
}
