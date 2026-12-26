import type { Device, DevicePackages } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from '../keys';

const readingLimit = 270_000;

const pathOf = (deviceId: Device['id']) => ({ params: { path: { deviceId } } });

export function usePrograms(deviceId: Device['id']) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.programs(deviceId),
    queryFn: ({ signal }): Promise<DevicePackages> =>
      unwrap(api.GET('/devices/{deviceId}/packages', { ...pathOf(deviceId), signal })),
  });
}

export function useReadPrograms(deviceId: Device['id']) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (): Promise<DevicePackages> =>
      unwrap(
        api.POST('/devices/{deviceId}/package-readings', {
          ...pathOf(deviceId),
          fetch: hubFetchWithin(readingLimit),
        }),
      ),
    onSuccess: (programs) => queryClient.setQueryData(deviceKeys.programs(deviceId), programs),
    onError: (error) => showFailure('Could not read the programs', error),
  });
}
