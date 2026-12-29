import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { confirm, pictures, showToast, type MenuItem } from '@tsynapse/ui';

import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { readAgain, useExplorerOf } from './explorer-queries';
import { nameOfPlace } from './place-words';
import type { Place } from './provider';

export function useServerMenu(deviceId: string): (place: Place) => readonly MenuItem[] {
  const { servers } = useExplorerOf(deviceId);
  const queryClient = useQueryClient();
  if (!servers) return () => [];

  const remove = async (place: Place) => {
    const name = nameOfPlace(place);
    const sure = await confirm({
      title: t`Remove ${name}?`,
      message: t`The files on the server stay. The computer forgets the address and the password.`,
      confirmLabel: t`Remove`,
      icon: 'delete',
      because: 'lost',
    });
    if (!sure) return;
    try {
      await servers.remove(deviceId, place.id);
      showToast({ title: t`${name} removed` });
    } catch (error) {
      showFailure(t`${name} was not removed`, error);
    }
    void readAgain(queryClient, deviceId);
  };

  return (place) => {
    if (place.kind !== 'server') return [];
    const compare = {
      name: 'key',
      label: t`Compare the key`,
      icon: pictures.keys,
      run: () => void openSheet('server-key-sheet', { deviceId, place }),
    };
    return [
      ...(place.state === 'changed_key' ? [compare] : []),
      {
        name: 'change',
        label: t`Change`,
        icon: pictures.rename,
        run: () => void openSheet('server-sheet', { deviceId, place }),
      },
      {
        name: 'remove',
        label: t`Remove`,
        icon: pictures.delete,
        danger: true,
        run: () => void remove(place),
      },
    ];
  };
}
