import { t } from '@lingui/core/macro';
import type { Api, UpdateBackupSettingsInputBody } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from '../keys';

const whileRunning = 5_000;

export type BackupChange = Pick<
  UpdateBackupSettingsInputBody,
  'enabled' | 'hour' | 'timeZone' | 'kept' | 'copiesAsked'
>;

const backupsOptions = (api: Api) =>
  queryOptions({
    queryKey: settingsKeys.backups,
    queryFn: ({ signal }) => unwrap(api.GET('/backup-state', { signal })),
  });

export function useBackups() {
  const { api } = useHub();
  return useQuery({
    ...backupsOptions(api),
    enabled: use(PageIsShown),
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
      const { queryKey } = backupsOptions(api);
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, saved);
    },
    onError: (error) => showFailure(t`Not saved`, error),
  });
}

export function useMakeBackup() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => unwrap(api.POST('/backups')),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: settingsKeys.backups }),
    onError: (error) => showFailure(t`No backup was started`, error),
  });
}
