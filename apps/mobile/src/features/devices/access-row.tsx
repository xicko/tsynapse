import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { confirm, Row } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { ownerAgrees } from '@/lock/authenticate';
import { useSingleMutation } from '@/queries/use-single-mutation';
import { timeAgo } from '@/time/format-time';

import { deviceKeys } from './keys';

type Named = Pick<Device, 'id' | 'displayName'>;

function useChangeAccess({ id: deviceId, displayName: name }: Named) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const path = { params: { path: { deviceId } } };
  return useSingleMutation({
    mutationKey: deviceKeys.access(deviceId),
    mutationFn: async (allowed: boolean) => {
      if (allowed) await api.PUT('/devices/{deviceId}/access', path);
      else await api.DELETE('/devices/{deviceId}/access', path);
    },
    onError: (error, allowed) =>
      showFailure(allowed ? t`${name} still has no access` : t`${name} still has access`, error),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: deviceKeys.list }),
        queryClient.invalidateQueries({ queryKey: deviceKeys.details }),
      ]),
  });
}

async function agreesToTake(name: string): Promise<boolean> {
  const agreed = await confirm({
    title: t`Take the access of ${name} away?`,
    message: t`It gets no messages and approves nothing, even if it is off now. The phone, its files and your tailnet stay open.`,
    confirmLabel: t`Take away`,
    icon: 'blocked',
    because: 'access',
  });
  return agreed && (await ownerAgrees(t`Take the access of ${name} away`));
}

async function agreesToGive(name: string): Promise<boolean> {
  const agreed = await confirm({
    title: t`Give ${name} its access back?`,
    message: t`It gets your messages again and can approve what agents ask for. Do this when you have it in your hand.`,
    confirmLabel: t`Give back`,
    icon: 'permission',
    because: 'access',
  });
  return agreed && (await ownerAgrees(t`Give ${name} its access back`));
}

export function AccessRow({ device, now }: { readonly device: Device; readonly now: number }) {
  const { displayName, accessTaken } = device;
  const { mutate, isPending } = useChangeAccess(device);
  if (accessTaken) {
    const { by } = accessTaken;
    const ago = timeAgo(accessTaken.at, now);
    const giveBack = async () => {
      if (await agreesToGive(displayName)) mutate(true);
    };
    return (
      <Row
        title={t`Give its access back`}
        detail={t`Taken away on ${by}, ${ago}`}
        icon="permission"
        busy={isPending}
        trailing={null}
        onPress={() => void giveBack()}
      />
    );
  }
  const takeAway = async () => {
    if (await agreesToTake(displayName)) mutate(false);
  };
  return (
    <Row
      title={t`Take its access away`}
      detail={t`The phone itself stays usable`}
      icon="blocked"
      danger
      busy={isPending}
      trailing={null}
      onPress={() => void takeAway()}
    />
  );
}
