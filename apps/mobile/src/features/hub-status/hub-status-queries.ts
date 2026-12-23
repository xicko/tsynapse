import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { hubStatusKeys } from './keys';

const everyMinute = 60_000;

export function useHubStatus() {
  const { api } = useHub();
  return useQuery({
    queryKey: hubStatusKeys.current,
    queryFn: ({ signal }) => unwrap(api.GET('/hub/status', { signal })),
    refetchInterval: everyMinute,
  });
}
