import type { Bark } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

const barkKey = ['services', 'bark'] as const;

function useOwnBark() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const ownPath = async () => {
    const { deviceId } = await unwrap(api.GET('/me'));
    return { path: { deviceId } };
  };
  return {
    api,
    ownPath,
    keep: (bark: Bark) => queryClient.setQueryData(barkKey, bark),
    readAgain: () => queryClient.invalidateQueries({ queryKey: barkKey }),
  };
}

export function useBark() {
  const { api, ownPath } = useOwnBark();
  return useQuery({
    queryKey: barkKey,
    queryFn: async ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/bark', { params: await ownPath(), signal })),
  });
}

export function useBarkTest() {
  const { api, ownPath, readAgain } = useOwnBark();
  return useMutation({
    mutationFn: async () => {
      const params = { ...(await ownPath()), query: { provider: 'bark' } } as const;
      await api.POST('/devices/{deviceId}/push-tests', { params });
    },
    onSettled: readAgain,
  });
}

export function useSaveBark() {
  const { api, ownPath, keep } = useOwnBark();
  return useMutation({
    mutationFn: async (address: string) =>
      unwrap(api.PUT('/devices/{deviceId}/bark', { params: await ownPath(), body: { address } })),
    onSuccess: keep,
  });
}

export function useMirrorToBark() {
  const { api, ownPath, keep } = useOwnBark();
  return useMutation({
    mutationFn: async (mirrored: boolean) =>
      unwrap(
        api.PATCH('/devices/{deviceId}/bark', { params: await ownPath(), body: { mirrored } }),
      ),
    onSuccess: keep,
  });
}

export function useDisconnectBark() {
  const { api, ownPath, keep } = useOwnBark();
  return useMutation({
    mutationFn: async () => {
      await api.DELETE('/devices/{deviceId}/bark', { params: await ownPath() });
    },
    onSuccess: () => keep({ state: 'off', mirrored: false }),
  });
}
