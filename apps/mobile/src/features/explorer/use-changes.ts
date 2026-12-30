import { t } from '@lingui/core/macro';
import { Copy, ListChecks, Pencil, Scissors, Trash2, Undo2 } from '@tamagui/lucide-icons';
import { showToast, type MenuItem } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

import { useExplorerOf } from './explorer-queries';
import { useHeldEntriesStore } from './held-entries';
import { nameOfPlace } from './place-words';
import type { Entry, Place } from './provider';
import { above, here, joined, partsOf, type Spot } from './spot';
import { mostChosen, type FolderChoice } from './use-folder-choice';
import { useKeepInSync } from './use-keep-in-sync';
import { usePacking } from './use-packing';
import { useRemoval, type ChosenOnes } from './use-removal';
import { useStartJob } from './use-start-job';

export type FolderChanges = {
  readonly makeFolder: (() => void) | undefined;
  readonly mayPaste: boolean;
  readonly actions: readonly MenuItem[];
  readonly packing: readonly MenuItem[];
  readonly menuOf: (entry: Entry) => readonly MenuItem[];
  readonly unpackAll: (() => void) | undefined;
  readonly openLast: (() => void) | undefined;
  readonly unpackOf: (entry: Entry) => (() => void) | undefined;
  readonly putBackOf: (entry: Entry) => (() => void) | undefined;
};

type FolderHere = {
  readonly places: readonly Place[];
  readonly canWrite: boolean;
  readonly archive: string | undefined;
  readonly entries: readonly Entry[];
  readonly choice: FolderChoice;
};
type Rights = {
  readonly mayWrite: boolean;
  readonly mayRemove: boolean;
  readonly putsBack: boolean;
};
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

function useActionsOn(spot: Spot, place: Place, { mayWrite, mayRemove, putsBack }: Rights) {
  const { goesToTrash, remove } = useRemoval(spot.deviceId, place);
  const start = useStartJob(spot.deviceId);
  const hold = useHeldEntriesStore((state) => state.hold);
  const folderName = partsOf(spot.path).at(-1) ?? nameOfPlace(place);
  const source = { from: spot, folderName };

  return (chosen: Chosen, onTaken: () => void): readonly MenuItem[] => {
    const holdThem = (moves: boolean) =>
      onOnes(chosen, (ones) => {
        hold({ ...source, moves, ...ones });
        onTaken();
      });
    const removeThem = onOnes(chosen, (ones) => {
      void remove(ones).then((isTaken) => isTaken && onTaken());
    });
    const putBack = {
      name: 'put-back',
      label: t`Put back`,
      icon: Undo2,
      run: onOnes(chosen, ({ wanted }) => {
        void start({ kind: 'restore', ...wanted }, source).then((isTaken) => isTaken && onTaken());
      }),
    };
    const move = { name: 'move', label: t`Move`, icon: Scissors, run: holdThem(true) };
    const removal = {
      name: 'delete',
      label: goesToTrash ? t`Move to the trash` : t`Delete`,
      icon: Trash2,
      danger: true,
      run: removeThem,
    };
    return [
      ...(putsBack ? [putBack] : []),
      { name: 'copy', label: t`Copy`, icon: Copy, run: holdThem(false) },
      ...(mayWrite ? [move] : []),
      ...(mayRemove ? [removal] : []),
    ];
  };
}

export function useFolderChanges(
  spot: Spot,
  place: Place,
  { places, canWrite, archive, entries, choice }: FolderHere,
): FolderChanges {
  const { selection, wanted } = choice;
  const { changes } = useExplorerOf(spot.deviceId);
  const mayChange = changes !== undefined;
  const mayWrite = mayChange && canWrite && place.can.includes('write');
  const mayArrange = mayWrite && place.kind !== 'trash';
  const isInTrash = place.kind === 'trash' && archive === undefined;
  const mayRemove = mayWrite || (mayChange && isInTrash);
  const putsBack = isInTrash && spot.deviceId === here;
  const actionsOn = useActionsOn(spot, place, { mayWrite, mayRemove, putsBack });
  const packingOf = usePacking(spot, place, mayArrange);
  const start = useStartJob(spot.deviceId);
  const mayUnpackBeside = mayChange && place.can.includes('write') && place.kind !== 'trash';

  const unpackBeside = (path: string) => () => {
    const items = [{ placeId: spot.placeId, path }];
    void start({ kind: 'unzip', items, to: { ...spot, path: above(path) } });
  };
  const syncingOf = useKeepInSync(spot, places);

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
  const onChosen = actionsOn(allChosen, selection.clear);
  const isRare = ({ name }: MenuItem) => isInTrash && name === 'copy';
  const oneOf = ({ name }: Entry): ChosenOnes => {
    const { placeId, path } = spot;
    return { wanted: { items: [{ placeId, path: joined(path, name) }] }, count: 1, name };
  };
  const packingOfOne = (entry: Entry) =>
    packingOf([entry], (work) => () => void work(oneOf(entry)));
  const actionsOnOne = (entry: Entry) =>
    actionsOn(
      () => oneOf(entry),
      () => undefined,
    );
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
      ...(archive === undefined ? syncingOf(entry) : []),
      ...actionsOnOne(entry),
    ];
  };
  return {
    makeFolder: mayArrange ? () => void openSheet('entry-name-sheet', { at: spot }) : undefined,
    mayPaste: mayArrange,
    actions: onChosen.filter((action) => !isRare(action)),
    packing: [...packing, ...onChosen.filter(isRare)],
    unpackAll: archive && mayUnpackBeside ? unpackBeside(archive) : undefined,
    menuOf: mayChange ? menuOf : () => [],
    openLast: mayChange
      ? () => void openSheet('last-changes-sheet', { deviceId: spot.deviceId })
      : undefined,
    unpackOf: (entry) => packingOfOne(entry).find(({ name }) => name === 'unzip')?.run,
    putBackOf: (entry) => actionsOnOne(entry).find(({ name }) => name === 'put-back')?.run,
  };
}
