import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { BackgroundServices } from 'tsynapse-native';

const serviceStateKey = ['service-state'];

export function useServiceState(services: BackgroundServices) {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: serviceStateKey,
    queryFn: () => services.readState(),
    networkMode: 'always',
    staleTime: 0,
    refetchInterval: 5_000,
  });
  const refresh = () => void queryClient.invalidateQueries({ queryKey: serviceStateKey });
  return { ...query, refresh };
}
