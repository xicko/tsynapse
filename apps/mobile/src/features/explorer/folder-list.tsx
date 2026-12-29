import { t } from '@lingui/core/macro';
import { scale } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';

import { GroupedList } from '@/queries/grouped-list';
import { QueryList } from '@/queries/query-list';
import { openSheet } from '@/sheets/open-sheet';

import { EntryRow, EntryTile } from './entry-look';
import type { useFolder } from './explorer-queries';
import type { FolderView } from './folder-look';
import type { Entry } from './provider';
import { joined, keyOf, opensAsFolder, type Spot } from './spot';

const tileWidth = 104;

type FolderListProps = {
  readonly spot: Spot;
  readonly query: ReturnType<typeof useFolder>['rows'];
  readonly search: string;
  readonly view: FolderView;
  readonly onOpen: (spot: Spot) => void;
};

export function FolderList({ spot, query, search, view, onOpen }: FolderListProps) {
  const empty = search
    ? {
        title: t`No file found`,
        message: t`Nothing here has "${search}" in its name.`,
        isPlain: true,
      }
    : { title: t`This folder is empty`, message: t`Files that are put here appear here.` };
  const list = {
    query,
    loading: t`Reading the folder…`,
    failed: t`Could not read this folder`,
    empty,
    listId: keyOf(spot),
  };
  const propsOf = (entry: Entry) => {
    const own = { ...spot, path: joined(spot.path, entry.name) };
    return {
      entry,
      spot: own,
      onOpen: () =>
        opensAsFolder(entry) ? onOpen(own) : void openSheet('entry-sheet', { spot: own }),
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
