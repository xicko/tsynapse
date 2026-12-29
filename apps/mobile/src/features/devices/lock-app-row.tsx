import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { Row } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';
import { timeAgo } from '@/time/format-time';

import { deviceKeys } from './keys';

function detailOf({ appLock, accessTaken, online }: Device, now: number): string {
  if (!appLock) return t`The rest of the phone stays open`;
  const ago = timeAgo(appLock.answeredAt ?? appLock.askedAt, now);
  if (appLock.state === 'locked') return t`Locked ${ago}`;
  if (appLock.state === 'open') return t`It has no screen lock, so it stays open`;
  if (accessTaken) return t`Asked. Without access it cannot answer`;
  return online ? t`Asked ${ago}, no answer yet` : t`Asked. It locks when it is online`;
}

export function LockAppRow({ device, now }: { readonly device: Device; readonly now: number }) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { id: deviceId, displayName: name } = device;
  const { mutate, isPending } = useSingleMutation({
    mutationKey: deviceKeys.appLock(deviceId),
    mutationFn: async () => {
      await api.POST('/devices/{deviceId}/app-lock', { params: { path: { deviceId } } });
    },
    onError: (error) => showFailure(t`${name} was not asked to lock tsynapse`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: deviceKeys.details }),
  });
  return (
    <Row
      title={t`Lock tsynapse there`}
      detail={detailOf(device, now)}
      icon="lock"
      busy={isPending}
      trailing={null}
      onPress={() => mutate()}
    />
  );
}
