import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { useLooks } from '../history/use-looks';
import { deviceKeys } from '../keys';

const lookEvery = 5_000;
const askAgainEvery = 60_000;

export function useRunningPrograms(deviceId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.runningPrograms(deviceId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/devices/{deviceId}/running-programs', { params: { path: { deviceId } }, signal }),
      ),
    enabled: useLooks(),
    refetchInterval: ({ state: { error } }) => (error ? askAgainEvery : lookEvery),
    retry: false,
  });
}
