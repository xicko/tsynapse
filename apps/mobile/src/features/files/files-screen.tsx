import { FileSearch, Upload } from '@tamagui/lucide-icons';
import { Button, FloatingButton, FloatingButtons, Reveal, SearchField, Swap } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn } from '@/components/page-column';
import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useShownItem } from '@/navigation/details/shown-item';
import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { SelectionBar, selectionMenu } from '@/selection/selection-bar';
import { useNow } from '@/time/use-now';

import { EntryListRow } from './entry-list-row';
import { EntryPage } from './entry-page';
import { FileSpace } from './file-space';
import { useFiles } from './files-queries';
import { LatestArrival } from './latest-arrival';
import type { FileOrder } from './keys';
import { openUploadSheet } from './open-upload-sheet';
import { openFileSearch } from './search/open-search';
import { shortestSearch } from './search/search-queries';
import { TransfersPanel } from './transfers/transfers-panel';
import { SortedBySize } from './sorted-by-size';
import { useChosenEntries } from './use-chosen-entries';
import { openEntry } from './use-entry-menu';

const nothingYet = {
  title: 'No files yet',
  message: 'Upload a file, and every device on your tailnet can download it here.',
};

const noFile = {
  title: 'Choose a file',
  message: 'Where it comes from and what you can do with it appear here.',
};

const upload = { label: 'Upload files', icon: Upload, onPress: () => openUploadSheet() };

export function FilesScreen() {
  const now = useNow();
  const wide = useHasSidebar();
  const address = useLocalSearchParams();
  const [typed, setTyped] = useState(() => textIn(address, 'q') ?? '');
  const search = useSettled(typed.trim());
  const [order, setOrder] = useState<FileOrder>(() =>
    textIn(address, 'order') === 'size' ? 'size' : 'newest',
  );
  useKeepInAddress({ q: search || undefined, order: order === 'size' ? order : undefined });
  const { shown, isShown } = useShownItem();
  useItemToOpen(openEntry);
  const files = useFiles(search, order);
  const { selection, actions } = useChosenEntries(files.data, shown);
  const nothingFound = {
    title: 'No file found',
    message: `Nothing here has "${search}" in its name.`,
  };

  return (
    <View flex={1} bg="$background">
      <ListAndDetails shown={shown} nothing={noFile} details={(id) => <EntryPage entryId={id} />}>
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
          <LatestArrival now={now} />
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
          <FloatingButtons>
            <FloatingButton {...upload} />
          </FloatingButtons>
        )}
      </ListAndDetails>
    </View>
  );
}
