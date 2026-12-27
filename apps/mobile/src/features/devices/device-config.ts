import type { DeviceConfig, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { useMutation } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { remoteKeys } from '@/features/remote/keys';
import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub, type HubSession } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { deviceListOptions, deviceOptions } from './device-options';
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

export type UnsavedConfig = { readonly change: ConfigChange; readonly waits: boolean };

export function useUnsavedConfig(): (deviceId: string) => UnsavedConfig {
  const requests = usePendingChanges<ChangeRequest>(deviceKeys.configChange);
  return (deviceId) => {
    const own = requests.filter(({ values }) => values.deviceId === deviceId);
    return {
      change: own.reduce<ConfigChange>((all, { values }) => ({ ...all, ...values.change }), {}),
      waits: own.some(({ waits }) => waits),
    };
  };
}

function store({ api, queryClient }: HubSession, deviceId: string, config: DeviceConfig): void {
  queryClient.setQueryData(
    deviceOptions(api, deviceId).queryKey,
    (device) => device && { ...device, config },
  );
  queryClient.setQueryData(
    deviceListOptions(api).queryKey,
    (list) =>
      list && {
        items: list.items.map((device) =>
          device.id === deviceId ? { ...device, config } : device,
        ),
      },
  );
}

export function configChange(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: deviceKeys.configChange,
    mutationFn: ({ deviceId, change }: ChangeRequest) =>
      unwrap(
        api.PATCH('/devices/{deviceId}/config', {
          params: { path: { deviceId } },
          body: change,
          fetch: hubFetchWithin(saveLimit),
        }),
      ),
    onSuccess: (config, { deviceId }) => store(session, deviceId, config),
    onError: (failure) =>
      showToast({
        title: isUnreachable(failure) ? 'Change not confirmed' : 'Not saved',
        message: failureMessage(failure),
        tone: 'error',
      }),
    onSettled: (_config, _error, { deviceId, change: { adbPort } }) => {
      const queryKeys = [deviceKeys.list, deviceKeys.detail(deviceId)];
      const stale = adbPort === undefined ? queryKeys : [...queryKeys, remoteKeys.connections];
      for (const queryKey of stale) void queryClient.invalidateQueries({ queryKey });
    },
  });
}

const askedNow = { meta: {}, networkMode: 'always', retry: false } as const;

function useConfigMutation(deviceId: string, waits: boolean) {
  return useMutation({
    ...configChange(useHub()),
    ...(waits ? undefined : askedNow),
    scope: { id: `device-config-${deviceId}` },
  });
}

export function useConfigSwitch(deviceId: string) {
  const { mutate, error } = useConfigMutation(deviceId, true);
  return { change: (values: ConfigChange) => mutate({ deviceId, change: values }), error };
}

export function useChangeConfig(deviceId: string) {
  const { mutateAsync, isPending, error } = useConfigMutation(deviceId, false);

  const change = (values: ConfigChange): Promise<boolean> =>
    mutateAsync({ deviceId, change: values }).then(
      () => true,
      () => false,
    );

  return { change, saving: isPending, error };
}
