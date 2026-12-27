import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { useLooks } from '../history/use-looks';
import { deviceKeys } from '../keys';

const askAgainEvery = 10 * 60_000;

export function useBatteryHistory(deviceId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.batteryHistory(deviceId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/devices/{deviceId}/battery-history', { params: { path: { deviceId } }, signal }),
      ),
    enabled: useLooks(),
    refetchInterval: askAgainEvery,
    retry: false,
  });
}
