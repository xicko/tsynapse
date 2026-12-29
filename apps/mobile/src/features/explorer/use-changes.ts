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
import { usePacking } from './use-packing';
import { useRemoval, type ChosenOnes } from './use-removal';

export type FolderChanges = {
  readonly makeFolder: (() => void) | undefined;
  readonly mayPaste: boolean;
  readonly actions: readonly MenuItem[];
  readonly packing: readonly MenuItem[];
  readonly menuOf: (entry: Entry) => readonly MenuItem[];
  readonly unpackOf: (entry: Entry) => (() => void) | undefined;
};

type FolderHere = {
  readonly canWrite: boolean;
  readonly entries: readonly Entry[];
  readonly choice: FolderChoice;
};
type Rights = { readonly mayWrite: boolean; readonly mayRemove: boolean };
type Chosen = () => ChosenOnes | undefined;

const tellTooMany = () =>
  showToast({
    title: t`These are too many at once`,
    message: t`Select at most ${mostChosen}, or all of them.`,
    tone: 'warning',
  });

const onOnes = (chosen: Chosen, work: (ones: ChosenOnes) => void) => () => {
  const ones = chosen();
  if (ones) work(ones);
  else tellTooMany();
};

function useActionsOn(spot: Spot, place: Place, { mayWrite, mayRemove }: Rights) {
  const { goesToTrash, remove } = useRemoval(spot.deviceId, place);
  const hold = useHeldEntriesStore((state) => state.hold);
  const folderName = partsOf(spot.path).at(-1) ?? nameOfPlace(place);

  return (chosen: Chosen, onTaken: () => void): readonly MenuItem[] => {
    const holdThem = (moves: boolean) =>
      onOnes(chosen, (ones) => {
        hold({ from: spot, folderName, moves, ...ones });
        onTaken();
      });
    const removeThem = onOnes(chosen, (ones) => {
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
  { canWrite, entries, choice }: FolderHere,
): FolderChanges {
  const { selection, wanted } = choice;
  const { changes } = useExplorerOf(spot.deviceId);
  const mayChange = changes !== undefined;
  const mayWrite = mayChange && canWrite && place.can.includes('write');
  const mayArrange = mayWrite && place.kind !== 'trash';
  const mayRemove = mayWrite || (mayChange && place.kind === 'trash');
  const actionsOn = useActionsOn(spot, place, { mayWrite, mayRemove });
  const packingOf = usePacking(spot, place, mayArrange);

  const allChosen = () => {
    const { count, ids } = selection;
    const ones = wanted();
    return ones && { wanted: ones, count, name: count === 1 ? ids[0] : undefined };
  };
  const seen = entries.filter(({ name }) => selection.isChosen([name]));
  const packing = packingOf(seen.length === selection.count ? seen : [], (work) =>
    onOnes(allChosen, (ones) => {
      void work(ones).then((isTaken) => isTaken && selection.clear());
    }),
  );
  const oneOf = ({ name }: Entry): ChosenOnes => {
    const { placeId, path } = spot;
    return { wanted: { items: [{ placeId, path: joined(path, name) }] }, count: 1, name };
  };
  const packingOfOne = (entry: Entry) =>
    packingOf([entry], (work) => () => void work(oneOf(entry)));
  const menuOf = (entry: Entry): readonly MenuItem[] => {
    const { name } = entry;
    const at = { ...spot, path: joined(spot.path, name) };
    const rename = {
      name: 'rename',
      label: t`Rename`,
      icon: Pencil,
      run: () => void openSheet('entry-name-sheet', { at, name }),
    };
    const choose = {
      name: 'choose',
      label: t`Select`,
      icon: ListChecks,
      run: () => selection.choose([name]),
    };
    return [
      choose,
      ...(mayArrange ? [rename] : []),
      ...packingOfOne(entry),
      ...actionsOn(
        () => oneOf(entry),
        () => undefined,
      ),
    ];
  };
  return {
    makeFolder: mayArrange ? () => void openSheet('entry-name-sheet', { at: spot }) : undefined,
    mayPaste: mayArrange,
    actions: actionsOn(allChosen, selection.clear),
    packing,
    menuOf: mayChange ? menuOf : () => [],
    unpackOf: (entry) => packingOfOne(entry).find(({ name }) => name === 'unzip')?.run,
  };
}
