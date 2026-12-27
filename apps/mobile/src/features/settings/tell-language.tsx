import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import { useDevices } from '@/features/devices/devices-queries';
import { deviceKeys } from '@/features/devices/keys';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { chosenLanguage } from '@/language/language';

import { settingsKeys } from './keys';

export function TellLanguage() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const current = useDevices().data?.find((device) => device.current);
  const language = chosenLanguage();
  const { mutate, isIdle } = useMutation({
    mutationKey: settingsKeys.language,
    mutationFn: (deviceId: string) =>
      unwrap(
        api.PATCH('/devices/{deviceId}/config', {
          params: { path: { deviceId } },
          body: { language },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: deviceKeys.list }),
  });
  const deviceId = current?.id;
  const isKnown = (current?.config.language ?? 'en') === language;

  useEffect(() => {
    if (deviceId !== undefined && !isKnown && isIdle) mutate(deviceId);
  }, [deviceId, isKnown, isIdle, mutate]);

  return null;
}
