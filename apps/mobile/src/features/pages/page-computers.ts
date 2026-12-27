import type { Api, MessageComputerList } from '@tsynapse/api';
import { queryOptions, useQuery } from '@tanstack/react-query';

import { useDevices } from '@/features/devices/devices-queries';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { pageKeys } from './keys';

export type PageComputer = {
  readonly id: string;
  readonly name: string;
  readonly online: boolean;
};

const nobody: readonly PageComputer[] = [];

export const pageComputersOptions = (api: Api) =>
  queryOptions({
    queryKey: pageKeys.computers,
    queryFn: async ({ signal }): Promise<MessageComputerList> => {
      try {
        return await unwrap(api.GET('/message-computers', { signal }));
      } catch (error) {
        if (isMissing(error)) return { items: [] };
        throw error;
      }
    },
  });

export function usePageScreens() {
  const { api } = useHub();
  return useQuery(pageComputersOptions(api));
}

export function usePageComputers(enabled = true): readonly PageComputer[] {
  const { api } = useHub();
  const { data: devices } = useDevices();
  const { data: found } = useQuery({ ...pageComputersOptions(api), enabled });
  if (!enabled || !devices || !found) return nobody;
  const ids = new Set(found.items.map(({ deviceId }) => deviceId));
  return devices
    .filter(({ id, current }) => ids.has(id) && !current)
    .map(({ id, displayName, online }) => ({ id, name: displayName, online }))
    .sort(
      (one, other) =>
        Number(other.online) - Number(one.online) || one.name.localeCompare(other.name),
    );
}
