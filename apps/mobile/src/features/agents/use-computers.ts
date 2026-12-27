import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { agentKeys } from './keys';

const namesLastFor = 5 * 60_000;

export type Computers = {
  readonly loading: boolean;
  readonly get: (nodeId: string) => Node | undefined;
  readonly nameOf: (nodeId: string) => string;
  readonly refetch: () => void;
};

export function useComputers(): Computers {
  const nodes = useNodes();
  const { data, isPending, refetch } = nodes;
  useTellMissing(nodes, t`computers`);
  const get = (nodeId: string) => data?.find(({ id }) => id === nodeId);
  return {
    loading: isPending,
    get,
    nameOf: (nodeId) => {
      const node = get(nodeId);
      if (node) return node.displayName;
      return data ? t`Unknown computer` : '…';
    },
    refetch: () => void refetch(),
  };
}

export function useDeviceName(deviceId: string | undefined): string {
  const { api } = useHub();
  const { data } = useQuery({
    queryKey: agentKeys.deviceNames,
    queryFn: ({ signal }) => unwrap(api.GET('/devices', { signal })),
    staleTime: namesLastFor,
    enabled: Boolean(deviceId),
  });
  const device = data?.items.find(({ id }) => id === deviceId);
  if (device?.current) return t`this device`;
  return device?.displayName ?? t`another device`;
}
