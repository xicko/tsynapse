import { t } from '@lingui/core/macro';
import { router, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';

import { RestsHidden } from '@/navigation/details/rests-hidden';
import { HasKeyboard } from '@/navigation/details/side';
import { leastForDetails, useFitsTwo } from '@/navigation/details/use-list-width';
import { PaneWidth, useContentSize } from '@/navigation/layout-store';
import { drawn, limitsOf } from '@/navigation/split/layout';
import { SplitView, type Split } from '@/navigation/split/split-view';

import { FolderPane } from './folder-pane';
import { nameOfHost } from './host-name';
import type { Hosts } from './hosts';
import { keyOf, partsOf, type Spot } from './spot';
import {
  addressOfFolders,
  foldersIn,
  goneTo,
  shownPanes,
  withBeside,
  withoutPane,
  type PaneId,
  type TwoFolders,
} from './two-folders';

const half = 50;

export const showFolders = (folders: TwoFolders) => router.setParams(addressOfFolders(folders));

const lineName = () => t`Width of the left folder`;
const hides = (name: string) => t`Hide ${name}`;

function useSplit(folders: TwoFolders) {
  const room = useContentSize();
  const fits = useFitsTwo();
  const [share, setShare] = useState(half);
  const [isHeld, setIsHeld] = useState(false);
  const { first, second, active } = folders;
  const isDivided = fits && first !== undefined && second !== undefined;
  const least = (leastForDetails / room.width) * 100;
  const held = Math.min(100 - least, Math.max(least, share));
  const { areas, lines } = drawn(
    isDivided ? { direction: 'right', share: held, first: 'first', second: 'second' } : active,
  );
  const idOf = (id: string): PaneId => (id === 'second' ? 'second' : 'first');
  const move = (to: number, holds: boolean) => {
    setShare(to);
    setIsHeld(holds);
  };
  const split: Split = {
    activeId: active,
    areas,
    lines,
    isHeld,
    show: (id) => showFolders({ ...folders, active: idOf(id) }),
    leave: (id) => showFolders(withoutPane(folders, idOf(id))),
    limitsOf: (line) => limitsOf(line, room, { width: leastForDetails, height: 0 }),
    hold: (_, to) => move(to, true),
    letGo: (_, to) => move(to, false),
  };
  return { split, mayDivide: fits && !isDivided, width: room.width };
}

export function FolderSides({ hosts }: { readonly hosts: Hosts }) {
  const folders = foldersIn(useLocalSearchParams());
  const { split, mayDivide, width } = useSplit(folders);
  const nameOf = ({ spot }: { readonly spot: Spot }) => {
    const host = hosts.open.find(({ deviceId }) => deviceId === spot.deviceId);
    const folder = partsOf(spot.path).at(-1);
    return [host ? nameOfHost(host) : t`Files`, folder].filter(Boolean).join(' · ');
  };
  return (
    <SplitView
      split={split}
      panes={shownPanes(folders)}
      idOf={({ id }) => id}
      nameOf={nameOf}
      nameOfLine={lineName}
      hides={hides}
    >
      {({ id, spot }) => {
        const go = (target: Spot) => showFolders(goneTo(folders, target, id));
        const area = split.areas.get(id);
        return (
          <RestsHidden hidden={area === undefined}>
            <HasKeyboard value={id === folders.active}>
              <PaneWidth value={(width * (area?.width ?? 100)) / 100}>
                <FolderPane
                  key={keyOf(spot)}
                  spot={spot}
                  onOpen={go}
                  onUp={go}
                  onBeside={mayDivide ? () => showFolders(withBeside(folders, spot)) : undefined}
                />
              </PaneWidth>
            </HasKeyboard>
          </RestsHidden>
        );
      }}
    </SplitView>
  );
}
