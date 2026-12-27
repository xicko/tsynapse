import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { Platform } from 'react-native';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { deviceTimeZone } from '@/time/format-time';

import { settingsKeys } from './keys';
import { settingsOptions, useSettings } from './settings-queries';

export function TellTimeZone() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { query, settings } = useSettings();
  const { dataUpdatedAt } = query;
  const { mutate } = useMutation({
    mutationKey: settingsKeys.timeZone,
    scope: { id: 'time-zone' },
    mutationFn: (timeZone: string) => unwrap(api.PATCH('/settings', { body: { timeZone } })),
    onSuccess: (saved) => queryClient.setQueryData(settingsOptions(api).queryKey, saved),
  });
  const known = settings?.timeZone;

  useEffect(() => {
    if (known === undefined) return;
    const here = deviceTimeZone();
    const mayTell = Platform.OS === 'web' ? known === '' : known !== here;
    if (mayTell) mutate(here);
  }, [known, dataUpdatedAt, mutate]);

  return null;
}
