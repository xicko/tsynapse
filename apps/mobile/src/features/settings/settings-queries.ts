import type { Settings, UpdateSettingsInputBody } from '@tsynapse/api';
import { useMutation, useMutationState, useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from './keys';

const saveLimit = 20_000;

export type SettingsChange = Pick<UpdateSettingsInputBody, 'alertsEnabled' | 'wakeEnabled'>;

export function useSettings() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: settingsKeys.current,
    queryFn: ({ signal }) => unwrap(api.GET('/settings', { signal })),
  });
  const changes = useMutationState({
    filters: { mutationKey: settingsKeys.change, status: 'pending' },
    select: (mutation) => mutation.state.variables as SettingsChange,
  });
  const unsaved = changes.reduce<SettingsChange>((all, change) => ({ ...all, ...change }), {});
  const settings: Settings | undefined = query.data && { ...query.data, ...unsaved };
  return { ...query, settings, unsaved };
}

export function useChangeSettings() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: settingsKeys.change,
    scope: { id: 'settings' },
    mutationFn: (change: SettingsChange) =>
      unwrap(api.PATCH('/settings', { body: change, fetch: hubFetchWithin(saveLimit) })),
    onSuccess: async (saved) => {
      await queryClient.cancelQueries({ queryKey: settingsKeys.current });
      queryClient.setQueryData(settingsKeys.current, saved);
    },
    onError: (error) =>
      showToast({
        title: isUnreachable(error) ? 'Change not confirmed' : 'Not saved',
        message: failureMessage(error),
        tone: 'error',
      }),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: settingsKeys.current }),
  });
}
