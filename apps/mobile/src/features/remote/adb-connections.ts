import type { AdbConnection, AdbConnectionList } from '@tsynapse/api';
import { useIsMutating, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { connectLimit } from './limits';

const lookAgainAfter = 5_000;

function lacks(deviceId: string, { items }: AdbConnectionList): boolean {
  return items.every((found) => found.deviceId !== deviceId || found.state !== 'device');
}

export function useAdbConnections(awaitedDeviceId?: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: remoteKeys.connections,
    queryFn: ({ signal }): Promise<AdbConnectionList> =>
      unwrap(api.GET('/adb/connections', { signal })),
    select: ({ items }): readonly AdbConnection[] => items,
    refetchOnMount: 'always',
    refetchInterval: ({ state: { data } }) =>
      awaitedDeviceId !== undefined && data && lacks(awaitedDeviceId, data)
        ? lookAgainAfter
        : false,
  });
}

export function useConnectionCheck(deviceId: string) {
  const queryClient = useQueryClient();
  return (error: unknown) => {
    const queryKey = remoteKeys.connections;
    const list = queryClient.getQueryData<AdbConnectionList>(queryKey);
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
    asking: data?.state === 'unauthorized' ? data.nodeId : undefined,
    refusal: error,
    forgetAttempt: reset,
  };
}
