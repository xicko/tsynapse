import type { Device } from '@tsynapse/api';
import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';

import { deviceKeys } from './keys';
import { wakeResultOf } from './wake-result';

const wakeLimit = 20_000;

export type Sleeper = Pick<Device, 'id' | 'displayName' | 'lastWake'>;

export function useWake(device: Sleeper) {
  const { id, displayName } = device;
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = deviceKeys.wake(id);
  const sending = useIsMutating({ mutationKey }) > 0;
  const { mutate, error } = useMutation({
    mutationKey,
    mutationFn: async () => {
      await api.POST('/devices/{deviceId}/wake', {
        params: { path: { deviceId: id } },
        fetch: hubFetchWithin(wakeLimit),
      });
    },
    onSuccess: () => {
      showToast({ title: `Waking ${displayName}`, message: 'It can take up to 3 minutes.' });
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: deviceKeys.detail(id) }),
        queryClient.invalidateQueries({ queryKey: deviceKeys.list }),
      ]);
    },
    onError: (failure) =>
      showToast({
        title: isUnreachable(failure) ? 'Wake not confirmed' : `Could not wake ${displayName}`,
        message: failureMessage(failure),
        tone: 'error',
      }),
  });
  const result = error ? undefined : wakeResultOf(device);

  const wake = () => {
    if (queryClient.isMutating({ mutationKey }) === 0) mutate();
  };

  return { wake, sending, waking: sending || result?.open === true, result, error };
}
