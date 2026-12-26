import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { BackgroundServices } from 'tsynapse-native';

export const serviceStateKey = ['service-state'];

type Watching = {
  readonly refetchInterval: number;
  readonly refetchOnWindowFocus: 'always';
};

function useStateOf(services: BackgroundServices, watching: Watching) {
  const queryClient = useQueryClient();
  const { data, error, refetch } = useQuery({
    queryKey: serviceStateKey,
    queryFn: () => services.readState(),
    networkMode: 'always',
    staleTime: 0,
    ...watching,
  });
  const refresh = () => void queryClient.invalidateQueries({ queryKey: serviceStateKey });
  return { data, error, refetch, refresh };
}

export function useServiceState(services: BackgroundServices) {
  return useStateOf(services, { refetchInterval: 5_000, refetchOnWindowFocus: 'always' });
}

export function useOccasionalServiceState(services: BackgroundServices) {
  return useStateOf(services, { refetchInterval: 60_000, refetchOnWindowFocus: 'always' });
}
