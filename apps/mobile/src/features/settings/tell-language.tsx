import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import { useDevices } from '@/features/devices/devices-queries';
import { deviceKeys } from '@/features/devices/keys';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { chosenLanguage, type Language } from '@/language/language';

import { settingsKeys } from './keys';

export function TellLanguage() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const current = useDevices().data?.find((device) => device.current);
  const { mutate, isIdle } = useMutation({
    mutationKey: settingsKeys.language,
    mutationFn: ({ deviceId, language }: { deviceId: string; language: Language }) =>
      unwrap(
        api.PATCH('/devices/{deviceId}/config', {
          params: { path: { deviceId } },
          body: { language },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: deviceKeys.list }),
  });
  const deviceId = current?.id;
  const known = current?.config.language ?? 'en';

  useEffect(() => {
    const language = chosenLanguage();
    if (deviceId !== undefined && known !== language && isIdle) mutate({ deviceId, language });
  }, [deviceId, known, isIdle, mutate]);

  return null;
}
