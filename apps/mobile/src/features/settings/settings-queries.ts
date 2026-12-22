import type { Settings, UpdateSettingsInputBody } from '@tsynapse/api';
import { useMutation, useMutationState, useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from './keys';

export type SettingsChange = Pick<UpdateSettingsInputBody, 'alertsEnabled' | 'wakeEnabled'>;

export function useSettings() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: settingsKeys.current,
    queryFn: ({ signal }) => unwrap(api.GET('/settings', { signal })),
  });
  const unsaved = useMutationState({
    filters: { mutationKey: settingsKeys.change, status: 'pending' },
    select: (mutation) => mutation.state.variables as SettingsChange,
  });
  const settings =
    query.data &&
    unsaved.reduce<Settings>((shown, change) => ({ ...shown, ...change }), query.data);
  return { ...query, settings };
}

export function useChangeSettings() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: settingsKeys.change,
    scope: { id: 'settings' },
    mutationFn: (change: SettingsChange) => unwrap(api.PATCH('/settings', { body: change })),
    onSuccess: async (saved) => {
      await queryClient.cancelQueries({ queryKey: settingsKeys.current });
      queryClient.setQueryData(settingsKeys.current, saved);
    },
    onError: (error) =>
      showToast({ title: 'Not saved', message: failureMessage(error), tone: 'error' }),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: settingsKeys.current }),
  });
}
