import { t } from '@lingui/core/macro';
import { FolderSync } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { openSheet } from '@/sheets/open-sheet';

import { fewestAtFirst, longestPath } from '../folders/folder-draft';
import { helpersOf, notOffered } from '../folders/folder-text';

import { placeAtHome } from './place-at-home';
import type { Entry, Place } from './provider';
import { joined, type Spot } from './spot';

export function useKeepInSync({ deviceId, placeId, path }: Spot, places: readonly Place[]) {
  const { data: nodes } = useNodes();
  const helpers = nodes ? helpersOf(nodes) : [];
  const own = helpers.find(({ node }) => node.id === deviceId);
  const ready = helpers.filter(({ obstacle }) => obstacle === undefined);
  const isAlone = ready.length < fewestAtFirst;

  return ({ name, kind, isHidden }: Entry): readonly MenuItem[] => {
    if (!own || own.obstacle === notOffered || kind !== 'folder' || isHidden) return [];
    const at = placeAtHome(places, placeId, joined(path, name));
    if (at === undefined || at.length > longestPath) return [];
    const alone = isAlone ? t`No other computer can sync folders` : undefined;
    return [
      {
        name: 'sync',
        label: t`Keep in sync…`,
        icon: FolderSync,
        blocked: own.obstacle?.title ?? alone,
        run: () => void openSheet('folder-sheet', { from: { nodeId: deviceId, path: at, name } }),
      },
    ];
  };
}
