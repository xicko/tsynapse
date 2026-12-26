import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { nodeKeys } from './keys';

export function useNodes() {
  const { api } = useHub();
  return useQuery({
    queryKey: nodeKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/nodes', { signal })),
    select: ({ items }) => items,
  });
}

export function useNode(nodeId: string) {
  return useNodes().data?.find(({ id }) => id === nodeId);
}

export function useInstallCommands() {
  const { api } = useHub();
  return useQuery({
    queryKey: nodeKeys.install,
    queryFn: ({ signal }) => unwrap(api.GET('/install-commands', { signal })),
    staleTime: 0,
  });
}
