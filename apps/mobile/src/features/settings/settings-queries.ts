import type { Settings, UpdateSettingsInputBody } from '@tsynapse/api';
import { useMutation, useQuery } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub, type HubSession } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from './keys';

const saveLimit = 20_000;

export type SettingsChange = Pick<
  UpdateSettingsInputBody,
  | 'agentAnswerMinutes'
  | 'agentHistoryDays'
  | 'agentsGoOn'
  | 'alertsEnabled'
  | 'quietWhileInUse'
  | 'wakeEnabled'
>;

export function useSettings() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: settingsKeys.current,
    queryFn: ({ signal }) => unwrap(api.GET('/settings', { signal })),
  });
  const changes = usePendingChanges<SettingsChange>(settingsKeys.change);
  const unsaved = changes.reduce<SettingsChange>((all, { values }) => ({ ...all, ...values }), {});
  const settings: Settings | undefined = query.data && { ...query.data, ...unsaved };
  return { ...query, settings, unsaved, waits: changes.some(({ waits }) => waits) };
}

export function settingsChange(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: settingsKeys.change,
    scope: { id: 'settings' },
    mutationFn: (change: SettingsChange) =>
      unwrap(api.PATCH('/settings', { body: change, fetch: hubFetchWithin(saveLimit) })),
    onSuccess: async (saved) => {
      await queryClient.cancelQueries({ queryKey: settingsKeys.current });
      queryClient.setQueryData(settingsKeys.current, saved);
    },
    onError: (error) => showFailure('Not saved', error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: settingsKeys.current }),
  });
}

export function useChangeSettings() {
  return useMutation(settingsChange(useHub()));
}
