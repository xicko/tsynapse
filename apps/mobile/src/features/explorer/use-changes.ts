import { t } from '@lingui/core/macro';
import { Copy, ListChecks, Pencil, Scissors, Trash2 } from '@tamagui/lucide-icons';
import { showToast, type MenuItem } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

import { useExplorerOf } from './explorer-queries';
import { useHeldEntriesStore } from './held-entries';
import { nameOfPlace } from './place-words';
import type { Entry, Place } from './provider';
import { joined, partsOf, type Spot } from './spot';
import { mostChosen, type FolderChoice } from './use-folder-choice';
import { useRemoval, type ChosenOnes } from './use-removal';

export type FolderChanges = {
  readonly makeFolder: (() => void) | undefined;
  readonly mayPaste: boolean;
  readonly actions: readonly MenuItem[];
  readonly menuOf: (entry: Entry) => readonly MenuItem[];
};

type Rights = { readonly mayWrite: boolean; readonly mayRemove: boolean };
type Chosen = () => ChosenOnes | undefined;

const tellTooMany = () =>
  showToast({
    title: t`These are too many at once`,
    message: t`Select at most ${mostChosen}, or all of them.`,
    tone: 'warning',
  });

function useActionsOn(spot: Spot, place: Place, { mayWrite, mayRemove }: Rights) {
  const { goesToTrash, remove } = useRemoval(spot.deviceId, place);
  const hold = useHeldEntriesStore((state) => state.hold);
  const folderName = partsOf(spot.path).at(-1) ?? nameOfPlace(place);

  return (chosen: Chosen, onTaken: () => void): readonly MenuItem[] => {
    const take = (work: (ones: ChosenOnes) => void) => () => {
      const ones = chosen();
      if (ones) work(ones);
      else tellTooMany();
    };
    const holdThem = (moves: boolean) =>
      take((ones) => {
        hold({ from: spot, folderName, moves, ...ones });
        onTaken();
      });
    const removeThem = take((ones) => {
      void remove(ones).then((isTaken) => isTaken && onTaken());
    });
    const move = { name: 'move', label: t`Move`, icon: Scissors, run: holdThem(true) };
    const removal = {
      name: 'delete',
      label: goesToTrash ? t`Move to the trash` : t`Delete`,
      icon: Trash2,
      danger: true,
      run: removeThem,
    };
    return [
      { name: 'copy', label: t`Copy`, icon: Copy, run: holdThem(false) },
      ...(mayWrite ? [move] : []),
      ...(mayRemove ? [removal] : []),
    ];
  };
}

export function useFolderChanges(
  spot: Spot,
  place: Place,
  { canWrite, choice }: { readonly canWrite: boolean; readonly choice: FolderChoice },
): FolderChanges {
  const { selection, wanted } = choice;
  const { changes } = useExplorerOf(spot.deviceId);
  const mayChange = changes !== undefined;
  const mayWrite = mayChange && canWrite && place.can.includes('write');
  const mayArrange = mayWrite && place.kind !== 'trash';
  const mayRemove = mayWrite || (mayChange && place.kind === 'trash');
  const actionsOn = useActionsOn(spot, place, { mayWrite, mayRemove });

  const allChosen = () => {
    const { count, ids } = selection;
    const ones = wanted();
    return ones && { wanted: ones, count, name: count === 1 ? ids[0] : undefined };
  };
  const menuOf = ({ name }: Entry): readonly MenuItem[] => {
    const { deviceId, placeId, path } = spot;
    const own = { placeId, path: joined(path, name) };
    const one = () => ({ wanted: { items: [own] }, count: 1, name });
    const rename = {
      name: 'rename',
      label: t`Rename`,
      icon: Pencil,
      run: () => void openSheet('entry-name-sheet', { at: { deviceId, ...own }, name }),
    };
    const choose = {
      name: 'choose',
      label: t`Select`,
      icon: ListChecks,
      run: () => selection.choose([name]),
    };
    return [choose, ...(mayArrange ? [rename] : []), ...actionsOn(one, () => undefined)];
  };
  return {
    makeFolder: mayArrange ? () => void openSheet('entry-name-sheet', { at: spot }) : undefined,
    mayPaste: mayArrange,
    actions: actionsOn(allChosen, selection.clear),
    menuOf: mayChange ? menuOf : () => [],
  };
}
