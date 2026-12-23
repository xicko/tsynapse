import type { UpdateBackupSettingsInputBody } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from '../keys';

const whileRunning = 5_000;

export type BackupChange = Pick<
  UpdateBackupSettingsInputBody,
  'enabled' | 'hour' | 'timeZone' | 'kept' | 'copiesAsked'
>;

export function useBackups() {
  const { api } = useHub();
  return useQuery({
    queryKey: settingsKeys.backups,
    queryFn: ({ signal }) => unwrap(api.GET('/backup-state', { signal })),
    refetchInterval: ({ state }) => (state.data?.running ? whileRunning : false),
  });
}

export function useChangeBackups() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    scope: { id: 'backups' },
    mutationFn: (body: BackupChange) => unwrap(api.PATCH('/backup-settings', { body })),
    onSuccess: async (saved) => {
      await queryClient.cancelQueries({ queryKey: settingsKeys.backups });
      queryClient.setQueryData(settingsKeys.backups, saved);
    },
    onError: (error) => showFailure('Not saved', error),
  });
}

export function useMakeBackup() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => unwrap(api.POST('/backups')),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: settingsKeys.backups }),
    onError: (error) => showFailure('No backup was started', error),
  });
}
