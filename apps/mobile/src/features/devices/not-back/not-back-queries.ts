import { t } from '@lingui/core/macro';
import type { NotBackThing } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useNode } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { useLooks } from '../history/use-looks';
import { deviceKeys } from '../keys';

const askAgainEvery = 60_000;

export function useNotBack(deviceId: string) {
  const { api } = useHub();
  const node = useNode(deviceId);
  const canTell = node?.connected === true && node.capabilities.includes('terminal');
  return useQuery({
    queryKey: deviceKeys.notBack(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/not-back', { params: { path: { deviceId } }, signal })),
    enabled: useLooks() && canTell,
    refetchInterval: ({ state }) => (state.data?.items.length ? askAgainEvery : false),
    retry: false,
  });
}

const ways = {
  start: {
    path: '/devices/{deviceId}/not-back/start',
    failed: (name: string) => t`Could not start ${name}`,
  },
  leave: {
    path: '/devices/{deviceId}/not-back/leave',
    failed: (name: string) => t`Could not leave off ${name}`,
  },
} as const;

export function useChooseNotBack(deviceId: string, { id, name }: NotBackThing) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutate, isPending } = useSingleMutation({
    mutationKey: [...deviceKeys.notBack(deviceId), id],
    mutationFn: async (way: keyof typeof ways) => {
      await api.POST(ways[way].path, { params: { path: { deviceId } }, body: { id } });
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: deviceKeys.notBack(deviceId) }),
  });
  const choose = (way: keyof typeof ways) =>
    mutate(way, { onError: (error) => showFailure(ways[way].failed(name), error) });
  return { choose, isPending };
}
