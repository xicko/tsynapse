import { plural, t } from '@lingui/core/macro';
import { ClipboardPaste, X } from '@tamagui/lucide-icons';
import { Button, IconButton, Reveal } from '@tsynapse/ui';
import { useState } from 'react';

import { BottomLine } from './bottom-line';
import { useHeldEntriesStore, type HeldEntries } from './held-entries';
import { nameOfHost } from './host-name';
import { hostIn, useHosts } from './hosts';
import { here, keyOf, type Spot } from './spot';
import { useStartJob } from './use-start-job';

const titleOf = ({ count, name }: HeldEntries): string =>
  name ?? plural(count, { one: '# item', other: '# items' });

type PasteLineProps = {
  readonly spot: Spot;
  readonly mayPaste: boolean;
  readonly isServer: boolean;
};

const mayTravel = (from: Spot, to: Spot): boolean =>
  from.deviceId === to.deviceId || (from.deviceId !== here && to.deviceId !== here);

function useDetail(held: HeldEntries | undefined, { spot, mayPaste, isServer }: PasteLineProps) {
  const { hosts } = useHosts();
  if (!held) return undefined;
  const { from, folderName, moves } = held;
  if (from.deviceId !== spot.deviceId) {
    const sender = hostIn(hosts, from.deviceId);
    const host = sender ? nameOfHost(sender) : folderName;
    if (!mayTravel(from, spot)) return t`Only to a folder on ${host}`;
    if (isServer) return t`From another device only to a disk, not to a server`;
    if (mayPaste) return t`From ${folderName} on ${host}`;
  }
  if (moves && keyOf(from) === keyOf(spot)) return t`To move, open another folder`;
  return mayPaste ? t`From ${folderName}` : t`Nothing can be put here`;
}

export function PasteLine(place: PasteLineProps) {
  const { spot, mayPaste, isServer } = place;
  const held = useHeldEntriesStore((state) => state.held);
  const forget = useHeldEntriesStore((state) => state.forget);
  const start = useStartJob(held?.from.deviceId ?? spot.deviceId);
  const [isStarting, setIsStarting] = useState(false);
  const detail = useDetail(held, place);
  const isSameFolder = held !== undefined && keyOf(held.from) === keyOf(spot);
  const isOnSameHost = held?.from.deviceId === spot.deviceId;
  const reaches = held !== undefined && mayTravel(held.from, spot) && (isOnSameHost || !isServer);
  const fits = reaches && mayPaste && !(isSameFolder && held.moves);

  const paste = async () => {
    if (!held) return;
    setIsStarting(true);
    const isTaken = await start({
      kind: held.moves ? 'move' : 'copy',
      ...held.wanted,
      to: spot,
      whenThere: isSameFolder ? 'both' : 'ask',
    });
    setIsStarting(false);
    if (isTaken) forget();
  };

  return (
    <Reveal open={held !== undefined}>
      {held ? (
        <BottomLine title={titleOf(held)} detail={detail}>
          <IconButton label={t`Cancel`} icon={X} onPress={forget} />
          {fits ? (
            <Button
              look="primary"
              icon={ClipboardPaste}
              busy={isStarting}
              onPress={() => void paste()}
            >
              {held.moves ? t`Move here` : t`Copy here`}
            </Button>
          ) : null}
        </BottomLine>
      ) : null}
    </Reveal>
  );
}
