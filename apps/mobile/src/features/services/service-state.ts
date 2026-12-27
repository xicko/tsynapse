import { useQuery, useQueryClient } from '@tanstack/react-query';
import { use } from 'react';
import type { BackgroundServices } from 'tsynapse-native';

import { PageIsShown } from '@/events/shown-age';

export const serviceStateKey = ['service-state'];

function useStateOf(services: BackgroundServices, every: number) {
  const queryClient = useQueryClient();
  const { data, error, refetch } = useQuery({
    queryKey: serviceStateKey,
    queryFn: () => services.readState(),
    networkMode: 'always',
    enabled: use(PageIsShown),
    staleTime: 0,
    refetchInterval: every,
    refetchOnWindowFocus: 'always',
  });
  const refresh = () => void queryClient.invalidateQueries({ queryKey: serviceStateKey });
  return { data, error, refetch, refresh };
}

export function useServiceState(services: BackgroundServices) {
  return useStateOf(services, 5_000);
}

export function useOccasionalServiceState(services: BackgroundServices) {
  return useStateOf(services, 60_000);
}
