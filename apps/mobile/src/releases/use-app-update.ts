import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import type { AppUpdates } from 'tsynapse-native';

const updateKey = ['app-update'];

export function useAppUpdate(updates: AppUpdates) {
  const queryClient = useQueryClient();
  const { data } = useQuery({
    queryKey: updateKey,
    queryFn: () => updates.read(),
    networkMode: 'always',
    staleTime: 0,
    refetchOnWindowFocus: 'always',
  });
  useEffect(
    () => updates.onChanged((state) => queryClient.setQueryData(updateKey, state)),
    [queryClient, updates],
  );
  const refresh = () => void queryClient.invalidateQueries({ queryKey: updateKey });
  return { state: data, refresh };
}
