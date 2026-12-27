import type { AdbConnection, AdbConnectionList, Api } from '@tsynapse/api';
import {
  queryOptions,
  useIsMutating,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { connectLimit } from './limits';

const awaitedLookAfter = 5_000;
const connectedLookAfter = 15_000;
const lookLasts = 10_000;

function lacks(deviceId: string, { items }: AdbConnectionList): boolean {
  return items.every((found) => found.deviceId !== deviceId || found.state !== 'device');
}

const connectionsOptions = (api: Api) =>
  queryOptions({
    queryKey: remoteKeys.connections,
    queryFn: ({ signal }) => unwrap(api.GET('/adb/connections', { signal })),
  });

export function useAdbConnections(watchedDeviceId?: string) {
  const { api } = useHub();
  return useQuery({
    ...connectionsOptions(api),
    select: ({ items }): readonly AdbConnection[] => items,
    refetchOnMount: 'always',
    enabled: use(PageIsShown),
    refetchInterval: ({ state: { data } }) => {
      if (watchedDeviceId === undefined || !data) return false;
      return lacks(watchedDeviceId, data) ? awaitedLookAfter : connectedLookAfter;
    },
  });
}

function onCable({ items }: AdbConnectionList): ReadonlySet<string> {
  const plugged = items.filter(({ cable, state }) => cable && state === 'device');
  return new Set(plugged.flatMap(({ deviceId }) => deviceId ?? []));
}

export function usePhonesOnCable(looks: boolean) {
  const { api } = useHub();
  const { data: phones, refetch } = useQuery({
    queryKey: remoteKeys.cables,
    queryFn: ({ signal }): Promise<AdbConnectionList> =>
      unwrap(api.POST('/adb/cable-checks', { signal })),
    select: onCable,
    enabled: looks,
    staleTime: lookLasts,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
  return { phones, lookAgain: () => void refetch() };
}

export function useConnectionCheck(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return (error: unknown) => {
    const { queryKey } = connectionsOptions(api);
    const list = queryClient.getQueryData(queryKey);
    if (error || !list || lacks(deviceId, list)) void queryClient.invalidateQueries({ queryKey });
  };
}

export function useConnectAdb(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = remoteKeys.connect(deviceId);
  const connecting = useIsMutating({ mutationKey }) > 0;
  const { mutate, data, error, reset } = useMutation({
    mutationKey,
    mutationFn: () =>
      unwrap(
        api.POST('/devices/{deviceId}/adb/connect', {
          params: { path: { deviceId } },
          fetch: hubFetchWithin(connectLimit),
        }),
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: remoteKeys.connections }),
  });
  return {
    connect: () => mutate(),
    connecting,
    answer: data,
    refusal: error,
    forgetAttempt: reset,
  };
}
