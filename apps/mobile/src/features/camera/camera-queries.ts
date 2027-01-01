import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { cameraKeys } from './keys';

export function useCameras(deviceId: string, isThere: boolean) {
  const { api } = useHub();
  return useQuery({
    queryKey: cameraKeys.list(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/cameras', { params: { path: { deviceId } }, signal })),
    enabled: isThere,
    staleTime: 0,
  });
}
