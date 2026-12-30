import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { failureLook } from '@/hub/show-failure';

import { useConnectionCheck } from './adb-connections';
import { remoteKeys } from './keys';
import { forgetAfter, remoteLimit } from './limits';
import { showObstacle } from './obstacles';
import { createSecret, type Secret } from './secret';

const allowedPin = /^[0-9A-Za-z]{4,64}$/;

export function findPinProblem(pin: string): string | undefined {
  return allowedPin.test(pin) ? undefined : t`Use 4 to 64 letters or digits.`;
}

export function useUnlock(device: Device) {
  const { id: deviceId, displayName } = device;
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
    onSuccess: () => showToast({ title: t`${displayName} is unlocked` }),
    onError: (failure) =>
      showObstacle(
        failureLook(t`Not unlocked`, failure, t`Unlock not confirmed`),
        failure,
        device,
        api,
      ),
    onSettled: (_unlocked, failure) => checkConnection(failure),
  });
  return {
    unlock: (pin: string) => {
      if (queryClient.isMutating({ mutationKey }) === 0) mutate(createSecret(pin));
    },
    unlocking,
    error,
    forgetProblem: reset,
  };
}
