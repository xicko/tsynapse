import type { Device, DeviceList } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub, type HubSession } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { useUnsavedConfig, withChange } from './device-config';
import { deviceKeys } from './keys';
import { wakeResultOf } from './wake-result';

function useWithUnsaved() {
  const unsaved = useUnsavedConfig();
  return (device: Device): Device => ({
    ...device,
    config: withChange(device.config, unsaved(device.id).change),
  });
}

function deviceList({ api }: Pick<HubSession, 'api'>) {
  return {
    queryKey: deviceKeys.list,
    queryFn: ({ signal }: { readonly signal: AbortSignal }): Promise<DeviceList> =>
      unwrap(api.GET('/devices', { signal })),
  };
}

export function useOutdatedSince(): string | undefined {
  return useQuery({
    ...deviceList(useHub()),
    select: ({ outdated, syncedAt }) => (outdated ? syncedAt : undefined),
  }).data;
}

export function useDevices() {
  const withUnsaved = useWithUnsaved();
  return useQuery({
    ...deviceList(useHub()),
    select: ({ items }): readonly Device[] => items.map(withUnsaved),
  });
}

export function useLookOf(deviceId: string) {
  return useQuery({
    ...deviceList(useHub()),
    select: ({ items }) => {
      const device = items.find(({ id }) => id === deviceId);
      if (!device) return undefined;
      const { config, online } = device;
      return { character: config.character, online, isWaking: wakeResultOf(device)?.open === true };
    },
  });
}

export function useDevice(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const withUnsaved = useWithUnsaved();
  return useQuery({
    queryKey: deviceKeys.detail(deviceId),
    queryFn: ({ signal }): Promise<Device> =>
      unwrap(api.GET('/devices/{deviceId}', { params: { path: { deviceId } }, signal })),
    initialData: () =>
      queryClient
        .getQueryData<DeviceList>(deviceKeys.list)
        ?.items.find((device) => device.id === deviceId),
    initialDataUpdatedAt: () => {
      const list = queryClient.getQueryState(deviceKeys.list);
      return list?.isInvalidated ? 0 : list?.dataUpdatedAt;
    },
    select: withUnsaved,
  });
}
