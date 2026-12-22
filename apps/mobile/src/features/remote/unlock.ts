import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';

import { useConnectionCheck } from './adb-connections';
import { remoteKeys } from './keys';
import { forgetAfter, remoteLimit } from './limits';
import { createSecret, type Secret } from './secret';

const allowedPin = /^[0-9A-Za-z]{4,64}$/;

export function findPinProblem(pin: string): string | undefined {
  return allowedPin.test(pin) ? undefined : 'Use 4 to 64 letters or digits.';
}

export function useUnlock(deviceId: string, deviceName: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = remoteKeys.unlock(deviceId);
  const unlocking = useIsMutating({ mutationKey }) > 0;
  const checkConnection = useConnectionCheck(deviceId);
  const { mutate, error, reset } = useMutation({
    mutationKey,
    gcTime: forgetAfter,
    mutationFn: async (pin: Secret) => {
      await api.POST('/devices/{deviceId}/adb/unlock', {
        params: { path: { deviceId } },
        body: { pin: pin.take() },
        fetch: hubFetchWithin(remoteLimit),
      });
    },
    onSuccess: () =>
      showToast({
        title: `PIN sent to ${deviceName}`,
        message: 'The device does not say whether it was the right one.',
      }),
    onError: (failure) =>
      showToast({
        title: isUnreachable(failure) ? 'Unlock not confirmed' : 'Not unlocked',
        message: failureMessage(failure),
        tone: 'error',
      }),
    onSettled: (_unlocked, failure) => checkConnection(failure),
  });
  return {
    unlock: (pin: string) => {
      if (queryClient.isMutating({ mutationKey }) === 0) mutate(createSecret(pin));
    },
    unlocking,
    problem: error ? failureMessage(error) : undefined,
    forgetProblem: reset,
  };
}
