import type { Device, DeviceConfig, DeviceList, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { useMutation, useMutationState, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { remoteKeys } from '@/features/remote/keys';
import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from './keys';

const saveLimit = 20_000;

export type ConfigChange = UpdateDeviceConfigInputBody;

type ChangeRequest = {
  readonly deviceId: string;
  readonly change: ConfigChange;
};

export function withChange(config: DeviceConfig, change: ConfigChange): DeviceConfig {
  const { name, macAddress, adbPort } = { ...config, ...change };
  return {
    ...config,
    ...change,
    name: name || undefined,
    macAddress: macAddress || undefined,
    adbPort: adbPort || undefined,
  };
}

export function useUnsavedConfig(): (deviceId: string) => ConfigChange {
  const requests = useMutationState({
    filters: { mutationKey: deviceKeys.configChange, status: 'pending' },
    select: (mutation) => mutation.state.variables as ChangeRequest,
  });
  return (deviceId) =>
    requests
      .filter((request) => request.deviceId === deviceId)
      .reduce<ConfigChange>((all, { change }) => ({ ...all, ...change }), {});
}

export function useChangeConfig(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const queryKeys = [deviceKeys.list, deviceKeys.detail(deviceId)];

  const store = (config: DeviceConfig) => {
    queryClient.setQueryData<Device>(
      deviceKeys.detail(deviceId),
      (device) => device && { ...device, config },
    );
    queryClient.setQueryData<DeviceList>(
      deviceKeys.list,
      (list) =>
        list && {
          items: list.items.map((device) =>
            device.id === deviceId ? { ...device, config } : device,
          ),
        },
    );
  };

  const { mutateAsync, isPending, error } = useMutation({
    mutationKey: deviceKeys.configChange,
    scope: { id: `device-config-${deviceId}` },
    mutationFn: ({ change }: ChangeRequest) =>
      unwrap(
        api.PATCH('/devices/{deviceId}/config', {
          params: { path: { deviceId } },
          body: change,
          fetch: hubFetchWithin(saveLimit),
        }),
      ),
    onSuccess: store,
    onError: (failure) =>
      showToast({
        title: isUnreachable(failure) ? 'Change not confirmed' : 'Not saved',
        message: failureMessage(failure),
        tone: 'error',
      }),
    onSettled: (_config, _error, { change: { adbPort } }) => {
      const stale = adbPort === undefined ? queryKeys : [...queryKeys, remoteKeys.connections];
      for (const queryKey of stale) void queryClient.invalidateQueries({ queryKey });
    },
  });

  const change = (values: ConfigChange): Promise<boolean> =>
    mutateAsync({ deviceId, change: values }).then(
      () => true,
      () => false,
    );

  return { change, saving: isPending, error };
}
