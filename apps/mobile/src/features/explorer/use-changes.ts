import { plural, t } from '@lingui/core/macro';
import { ListChecks, Pencil, Trash2 } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';

import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { readAgain, useExplorerOf } from './explorer-queries';
import type { ChosenEntries, Entry, Place } from './provider';
import { joined, type Spot } from './spot';
import { useStartedJobsStore } from './started-jobs';
import { codeOf } from './troubles';
import { mostChosen, type FolderChoice } from './use-folder-choice';

type ChosenOnes = {
  readonly wanted: ChosenEntries | undefined;
  readonly count: number;
  readonly name: string | undefined;
};

export type FolderChanges = {
  readonly makeFolder: (() => void) | undefined;
  readonly actions: readonly MenuItem[];
  readonly menuOf: (entry: Entry) => readonly MenuItem[];
};

const question = ({ count, name }: ChosenOnes, hasTrash: boolean) => ({
  title:
    name === undefined
      ? plural(count, { one: 'Delete # item?', other: 'Delete # items?' })
      : t`Delete “${name}”?`,
  message: hasTrash
    ? t`This cannot be undone.`
    : t`This place has no trash, so this cannot be undone.`,
  confirmLabel: t`Delete`,
  icon: 'delete' as const,
  because: 'lost' as const,
});

function useRemoval(spot: Spot, place: Place, onStarted: () => void) {
  const { deviceId } = spot;
  const { changes } = useExplorerOf(deviceId);
  const queryClient = useQueryClient();
  const follow = useStartedJobsStore((state) => state.follow);
  const isTrash = place.kind === 'trash';
  const goesToTrash = place.can.includes('trash') && !isTrash;

  const remove = async (chosen: ChosenOnes) => {
    const { wanted } = chosen;
    if (!changes) return;
    if (!wanted) {
      showToast({
        title: t`These are too many at once`,
        message: t`Select at most ${mostChosen}, or all of them.`,
        tone: 'warning',
      });
      return;
    }
    if (!goesToTrash && !(await confirm(question(chosen, isTrash)))) return;
    try {
      const kind = goesToTrash ? 'trash' : 'delete';
      follow(deviceId, await changes.start({ deviceId, kind, ...wanted }));
      onStarted();
    } catch (error) {
      if (codeOf(error) !== 'stale') {
        showFailure(t`Nothing was deleted`, error);
        return;
      }
      void readAgain(queryClient, deviceId);
      showToast({
        title: t`This folder has changed`,
        message: t`Look at it, then select again.`,
        tone: 'warning',
      });
    }
  };
  return { goesToTrash, remove };
}

export function useFolderChanges(
  spot: Spot,
  place: Place,
  { canWrite, choice }: { readonly canWrite: boolean; readonly choice: FolderChoice },
): FolderChanges {
  const { selection, wanted } = choice;
  const { changes } = useExplorerOf(spot.deviceId);
  const { goesToTrash, remove } = useRemoval(spot, place, selection.clear);
  const mayWrite = changes !== undefined && canWrite && place.can.includes('write');
  const mayRemove = mayWrite || (changes !== undefined && place.kind === 'trash');
  const removal = {
    name: 'delete',
    label: goesToTrash ? t`Move to the trash` : t`Delete`,
    icon: Trash2,
    danger: true,
  } as const;
  const actions: readonly MenuItem[] = [
    {
      ...removal,
      run: () =>
        void remove({
          wanted: wanted(),
          count: selection.count,
          name: selection.count === 1 ? selection.ids[0] : undefined,
        }),
    },
  ];
  const menuOf = (entry: Entry): readonly MenuItem[] => {
    const { name } = entry;
    const { deviceId, placeId, path } = spot;
    const own = { placeId, path: joined(path, name) };
    const rename = {
      name: 'rename',
      label: t`Rename`,
      icon: Pencil,
      run: () => void openSheet('entry-name-sheet', { at: { deviceId, ...own }, name }),
    };
    return [
      ...(mayWrite ? [rename] : []),
      {
        name: 'choose',
        label: t`Select`,
        icon: ListChecks,
        run: () => selection.choose([name]),
      },
      { ...removal, run: () => void remove({ wanted: { items: [own] }, count: 1, name }) },
    ];
  };
  return {
    makeFolder: mayWrite ? () => void openSheet('entry-name-sheet', { at: spot }) : undefined,
    actions,
    menuOf: mayRemove ? menuOf : () => [],
  };
}
