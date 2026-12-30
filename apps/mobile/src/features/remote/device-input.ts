import { plural, t } from '@lingui/core/macro';
import type { Device, DeviceInputInputBody } from '@tsynapse/api';
import {
  useMutation,
  useMutationState,
  useQueryClient,
  type MutationKey,
  type QueryClient,
} from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { failureLook } from '@/hub/show-failure';

import { useConnectionCheck } from './adb-connections';
import { remoteKeys } from './keys';
import { forgetAfter, remoteLimit } from './limits';
import { showObstacle } from './obstacles';

const maxQueued = 20;

export type DeviceInput = DeviceInputInputBody;

type InputRequest = {
  readonly take: () => DeviceInput;
};

function dropQueued(queryClient: QueryClient, mutationKey: MutationKey): number {
  const cache = queryClient.getMutationCache();
  const queued = cache.findAll({ mutationKey, predicate: ({ state }) => state.isPaused });
  for (const mutation of queued) cache.remove(mutation);
  return queued.length;
}

const alsoDropped = (dropped: number) =>
  dropped > 0
    ? plural(dropped, { one: '(# more was not sent)', other: '(# more were not sent)' })
    : undefined;

export function useDeviceInput(device: Device) {
  const { id: deviceId } = device;
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = remoteKeys.inputs(deviceId);
  const checkConnection = useConnectionCheck(deviceId);

  const { mutate } = useMutation({
    mutationKey,
    scope: { id: `adb-inputs-${deviceId}` },
    gcTime: forgetAfter,
    mutationFn: async ({ take }: InputRequest) => {
      await api.POST('/devices/{deviceId}/adb/input', {
        params: { path: { deviceId } },
        body: take(),
        fetch: hubFetchWithin(remoteLimit),
      });
    },
    onError: (error) =>
      showObstacle(
        failureLook(t`Not sent`, error, t`Not confirmed`),
        error,
        device,
        api,
        alsoDropped(dropQueued(queryClient, mutationKey)),
      ),
    onSettled: (_sent, error) => checkConnection(error),
  });

  const sending = useMutationState({
    filters: { mutationKey, status: 'pending' },
    select: ({ mutationId }) => mutationId,
  }).length;

  const send = (take: () => DeviceInput, onSent?: () => void) => {
    if (queryClient.isMutating({ mutationKey }) >= maxQueued) return;
    mutate({ take }, { onSuccess: onSent });
  };

  return { send, sending };
}
