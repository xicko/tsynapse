import { Folder, FolderSync, Inbox, Send } from '@tamagui/lucide-icons';
import { PageTabs, type PageTab } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { View } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { useTabInAddress } from '@/components/tab-in-address';
import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { useFolders } from '@/features/folders/folder-queries';
import { FoldersTab } from '@/features/folders/folders-tab';
import { isMissing } from '@/hub/is-missing';
import { useShownItem } from '@/navigation/details/shown-item';
import { SelectionBar } from '@/selection/selection-bar';

import { ArrivedTab } from './arrived/arrived-tab';
import { useNewArrivals } from './arrived/seen-arrivals';
import { FilesTab } from './files-tab';
import { useFiles } from './files-queries';
import type { FileOrder } from './keys';
import { MoreFiles } from './more-files';
import { openUploadSheet } from './open-upload-sheet';
import { FileBeside } from './page/file-page';
import { openFileSearch } from './search/open-search';
import { shortestSearch } from './search/search-queries';
import { TransfersPanel } from './transfers/transfers-panel';
import { SortedBySize } from './sorted-by-size';
import { useChosenEntries } from './use-chosen-entries';
import { openEntry } from './use-entry-menu';

function useFilesTabs(newArrivals: number): readonly PageTab<FilesTabName>[] {
  const sending = underWay(useTransfers()).filter(({ record }) => record.kind === 'upload').length;
  const syncsFolders = !isMissing(useFolders().error);
  const arrived = { name: 'arrived', label: 'Arrived', icon: Inbox, count: newArrivals } as const;
  const folders = { name: 'folders', label: 'Synced folders', icon: FolderSync } as const;
  return [
    { name: 'files', label: 'Files', icon: Folder },
    ...(downloadStore ? [arrived] : []),
    { name: 'sent', label: 'Sent', icon: Send, count: sending },
    ...(syncsFolders ? [folders] : []),
  ];
}

const orderIn = (text: string | undefined): FileOrder =>
  text === 'size' || text === 'oldest' ? text : 'newest';

export function FilesScreen() {
  const address = useLocalSearchParams();
  const [typed, setTyped] = useState(() => textIn(address, 'q') ?? '');
  const search = useSettled(typed.trim());
  const [order, setOrder] = useState(() => orderIn(textIn(address, 'order')));
  useKeepInAddress({ q: search || undefined, order: order === 'newest' ? undefined : order });
  useItemToOpen(openEntry);
  const { shown } = useShownItem();
  const files = useFiles(search, order);
  const chosen = useChosenEntries(files.data, shown);
  const transfers = useTransfers();
  const newArrivals = useNewArrivals(transfers);
  const tabs = useFilesTabs(newArrivals);
  const [tab, setTab] = useTabInAddress<FilesTabName>([
    'files',
    ...tabs.slice(1).map(({ name }) => name),
  ]);
  const { selection, actions } = chosen;

  return (
    <View flex={1} bg="$background">
      <ListAndDetails
        shown={shown}
        nothing={noFile}
        details={(id) => (
          <FileBeside entryId={id}>
            <EntryPage entryId={id} />
          </FileBeside>
        )}
      >
        <PageColumn kind="list" pb="$2" gap="$3">
          <Swap at={selection.choosing ? 'selection' : 'search'}>
            {selection.choosing ? (
              <SelectionBar selection={selection} actions={actions} />
            ) : (
              <XStack>
                <SearchField label="Search files" value={typed} onChange={setTyped} />
              </XStack>
            )}
          </Swap>
          <Reveal open={search.length >= shortestSearch} inGap="$3">
            <Button
              look="outline"
              self="flex-start"
              icon={FileSearch}
              onPress={() => openFileSearch(search)}
            >
              Search on all computers
            </Button>
          </Reveal>
          <FileSpace onPress={() => setOrder('size')} />
          <Reveal open={order === 'size'} inGap="$3">
            <SortedBySize onClear={() => setOrder('newest')} />
          </Reveal>
          <MoreFiles now={now} />
        </PageColumn>
        <TransfersPanel />
        <GroupedList
          query={files}
          loading="Loading files…"
          failed="Could not load files"
          empty={search ? nothingFound : nothingYet}
          keyOf={({ id }) => id}
          renderItem={(entry) => (
            <EntryListRow
              entry={entry}
              now={now}
              shown={isShown(entry.id)}
              selection={selection}
              selectionActions={selectionMenu(selection, actions)}
            />
          )}
        />
        {wide ? (
          <HeaderAction {...upload} />
        ) : (
          <FoldersTab />
        )}
      </PageTabs>
    </View>
  );
}
