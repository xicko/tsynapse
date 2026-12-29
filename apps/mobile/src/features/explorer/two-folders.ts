import type { AddressPart, ShownAddress } from '@/components/keep-in-address';

import { addressOf, spotIn, type Spot } from './spot';

export type PaneId = 'first' | 'second';

export type TwoFolders = {
  readonly first: Spot | undefined;
  readonly second: Spot | undefined;
  readonly active: PaneId;
};

const paneIds: readonly PaneId[] = ['first', 'second'];
const other = { first: 'second', second: 'first' } as const;

export function foldersIn(shown: ShownAddress): TwoFolders {
  const { on2, place2, path2, side } = shown;
  const first = spotIn(shown);
  const second = spotIn({ on: on2, place: place2, path: path2 });
  const wanted = side === '2' ? 'second' : 'first';
  const active = { first, second }[wanted] ? wanted : other[wanted];
  return { first, second, active };
}

export function addressOfFolders({ first, second, active }: TwoFolders): AddressPart {
  const { on, place, path } = first ? addressOf(first) : noAddress;
  const beside = second ? addressOf(second) : noAddress;
  return {
    on,
    place,
    path,
    on2: beside.on,
    place2: beside.place,
    path2: beside.path,
    side: active === 'second' && second ? '2' : undefined,
  };
}

const noAddress = { on: undefined, place: undefined, path: undefined };

export const shownPanes = (folders: TwoFolders): readonly { id: PaneId; spot: Spot }[] =>
  paneIds.flatMap((id) => {
    const spot = folders[id];
    return spot ? [{ id, spot }] : [];
  });

export const goneTo = (folders: TwoFolders, spot: Spot, pane = folders.active): TwoFolders => ({
  ...folders,
  [pane]: spot,
  active: pane,
});

export const withBeside = (folders: TwoFolders, spot: Spot): TwoFolders =>
  goneTo(folders, spot, other[folders.active]);

export const withoutPane = (folders: TwoFolders, pane: PaneId): TwoFolders => ({
  ...folders,
  [pane]: undefined,
  active: other[pane],
});
