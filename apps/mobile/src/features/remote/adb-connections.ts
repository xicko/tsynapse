import type { AdbConnection } from '@tsynapse/api';
import { useIsMutating, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { connectLimit } from './limits';

export function useAdbConnections() {
  const { api } = useHub();
  return useQuery({
    queryKey: remoteKeys.connections,
    queryFn: ({ signal }) => unwrap(api.GET('/adb/connections', { signal })),
    select: ({ items }): readonly AdbConnection[] => items,
  });
}

export function useConnectAdb(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = remoteKeys.connect(deviceId);
  const connecting = useIsMutating({ mutationKey }) > 0;
  const { mutate, data, error } = useMutation({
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
  return { connect: () => mutate(), connecting, answer: data, error };
}
