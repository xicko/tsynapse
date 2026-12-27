import { useQuery } from '@tanstack/react-query';

import { useLooks } from '@/features/devices/history/use-looks';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { deviceTimeZone } from '@/time/format-time';

import { agentKeys } from '../keys';

const askAgainEvery = 60_000;

export function useTokenDays() {
  const { api } = useHub();
  const timeZone = deviceTimeZone();
  return useQuery({
    queryKey: agentKeys.tokenDays(timeZone),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-token-days', { params: { query: { timeZone } }, signal })),
    enabled: useLooks(),
    refetchInterval: askAgainEvery,
    retry: false,
  });
}

export function useLimitDays() {
  const { api } = useHub();
  const timeZone = deviceTimeZone();
  return useQuery({
    queryKey: agentKeys.limitDays(timeZone),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-limit-days', { params: { query: { timeZone } }, signal })),
    enabled: useLooks(),
    refetchInterval: askAgainEvery,
    retry: false,
  });
}
