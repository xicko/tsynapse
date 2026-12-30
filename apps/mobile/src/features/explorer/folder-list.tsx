import { t } from '@lingui/core/macro';
import { Info } from '@tamagui/lucide-icons';
import { scale } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';

import { GroupedList } from '@/queries/grouped-list';
import { QueryList } from '@/queries/query-list';
import { selectionMenu } from '@/selection/selection-bar';
import type { Selection } from '@/selection/use-selection';
import { openSheet } from '@/sheets/open-sheet';

import { EntryRow, EntryTile } from './entry-look';
import type { useFolder } from './explorer-queries';
import type { FolderView } from './folder-look';
import type { Entry } from './provider';
import { joined, keyOf, opensInPlace, opensOutside, type Spot } from './spot';
import type { FolderChanges } from './use-changes';

const tileWidth = 104;

type FolderListProps = {
  readonly spot: Spot;
  readonly query: ReturnType<typeof useFolder>['rows'];
  readonly search: string;
  readonly archive: string | undefined;
  readonly view: FolderView;
  readonly selection: Selection;
  readonly changes: FolderChanges;
  readonly onOpen: (spot: Spot) => void;
};

export function FolderList({
  spot,
  query,
  search,
  archive,
  view,
  selection,
  changes,
  onOpen,
}: FolderListProps) {
  const empty = search
    ? {
        title: t`No file found`,
        message: t`Nothing here has "${search}" in its name.`,
        isPlain: true,
      }
    : {
        title: spot.path === archive ? t`This archive is empty` : t`This folder is empty`,
        message: archive
          ? t`An archive can only be read here.`
          : t`Files that are put here appear here.`,
      };
  const list = {
    query,
    loading: t`Reading the folder…`,
    failed: t`Could not read this folder`,
    empty,
    listId: keyOf(spot),
  };
  const propsOf = (entry: Entry) => {
    const own = { ...spot, path: joined(spot.path, entry.name) };
    const row = [entry.name];
    const mayBeFolder = entry.kind === 'link' && entry.leadsTo === undefined;
    const openOwn = () => onOpen(own);
    const seeDetails = () =>
      void openSheet('entry-sheet', {
        spot: own,
        isNested: archive !== undefined && entry.kind === 'file' && opensOutside(own),
        onOpen: mayBeFolder || entry.isArchive ? openOwn : undefined,
        onUnpack: changes.unpackOf(entry),
        onPutBack: changes.putBackOf(entry),
      });
    const changing = changes.menuOf(entry);
    const details = { name: 'details', label: t`Details`, icon: Info, run: seeDetails };
    return {
      entry,
      spot: own,
      chosen: selection.isChosen(row),
      actions: selection.choosing
        ? selectionMenu(selection, [...changes.packing, ...changes.actions])
        : [details, ...changing],
      onPress: (event: unknown) => {
        if (changing.length > 0 && selection.takesPress(event, row)) return;
        if (opensInPlace(entry)) openOwn();
        else seeDetails();
      },
    };
  };
  if (view === 'grid') {
    return (
      <QueryList
        key="grid"
        {...list}
        keyOf={({ name }) => name}
        minColumnWidth={tileWidth}
        gap={scale.space[2]}
        renderItem={(entry) => <EntryTile {...propsOf(entry)} />}
      />
    );
  }
  return (
    <GroupedList
      key="list"
      {...list}
      keyOf={({ name }) => name}
      shape={<SkeletonGroup icon={40} />}
      renderItem={(entry) => <EntryRow {...propsOf(entry)} />}
    />
  );
}
