import type { Device } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';

import { useUnsavedConfig, withChange } from './device-config';
import { deviceListOptions, deviceOptions } from './device-options';
import { wakeResultOf } from './wake-result';

function useWithUnsaved() {
  const unsaved = useUnsavedConfig();
  return (device: Device): Device => ({
    ...device,
    config: withChange(device.config, unsaved(device.id).change),
  });
}

export function useOutdatedSince(): string | undefined {
  const { api } = useHub();
  return useQuery({
    ...deviceListOptions(api),
    select: ({ outdated, syncedAt }) => (outdated ? syncedAt : undefined),
  }).data;
}

export function useDevices() {
  const withUnsaved = useWithUnsaved();
  const { api } = useHub();
  return useQuery({
    ...deviceListOptions(api),
    select: ({ items }): readonly Device[] => items.map(withUnsaved),
  });
}

export function useLookOf(deviceId: string) {
  const { api } = useHub();
  return useQuery({
    ...deviceListOptions(api),
    select: ({ items }) => {
      const device = items.find(({ id }) => id === deviceId);
      if (!device) return undefined;
      const { config, online } = device;
      return {
        character: config.character,
        online,
        isWaking: wakeResultOf(device)?.open === true,
        isInUse: device.inUseSince !== undefined,
        asleepSince: online ? undefined : device.lastSeenAt,
      };
    },
  });
}

export function useDevice(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const withUnsaved = useWithUnsaved();
  const list = deviceListOptions(api).queryKey;
  return useQuery({
    ...deviceOptions(api, deviceId),
    initialData: () =>
      queryClient.getQueryData(list)?.items.find((device) => device.id === deviceId),
    initialDataUpdatedAt: () => {
      const state = queryClient.getQueryState(list);
      return state?.isInvalidated ? 0 : state?.dataUpdatedAt;
    },
    select: withUnsaved,
  });
}
