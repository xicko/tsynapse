import { Upload } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons, SearchField, showToast } from '@tsynapse/ui';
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

import { DropZone } from './drop-zone';
import { FileListRow } from './file-list-row';
import { FilePage } from './file-page';
import { FileSpace } from './file-space';
import { useFiles } from './files-queries';
import { LatestArrival } from './latest-arrival';
import { openUploadSheet } from './open-upload-sheet';
import { TransfersPanel } from './transfers/transfers-panel';
import { useChosenFiles } from './use-chosen-files';
import { openFile } from './use-file-menu';

const buttonSpace = 80;

const nothingYet = {
  title: 'No files yet',
  message: 'Upload a file, and every device on your tailnet can download it here.',
};

const noFile = {
  title: 'Choose a file',
  message: 'Where it comes from and what you can do with it appear here.',
};

const upload = { label: 'Upload files', icon: Upload, onPress: () => openUploadSheet() };

function refuse(problem: string) {
  showToast({ title: 'Not uploaded', message: problem, tone: 'error' });
}

export function FilesScreen() {
  const now = useNow();
  const wide = useHasSidebar();
  const address = useLocalSearchParams();
  const [typed, setTyped] = useState(() => textIn(address, 'q') ?? '');
  const search = useSettled(typed.trim());
  useKeepInAddress({ q: search || undefined });
  const { shown, isShown } = useShownItem();
  useItemToOpen((id) => openFile({ id }));
  const files = useFiles(search);
  const { selection, actions } = useChosenFiles(files.data, shown);
  const nothingFound = {
    title: 'No file found',
    message: `No file name contains "${search}".`,
  };

  return (
    <View flex={1} bg="$background">
      <DropZone fill onFiles={openUploadSheet} onRefused={refuse}>
        <ListAndDetails shown={shown} nothing={noFile} details={(id) => <FilePage fileId={id} />}>
          <PageColumn kind="list" pb="$2" gap="$3">
            {selection.choosing ? (
              <SelectionBar selection={selection} actions={actions} />
            ) : (
              <XStack>
                <SearchField label="Search files" value={typed} onChange={setTyped} />
              </XStack>
            )}
            <FileSpace />
            <LatestArrival now={now} />
          </PageColumn>
          <TransfersPanel />
          <GroupedList
            query={files}
            loading="Loading files…"
            failed="Could not load files"
            empty={search ? nothingFound : nothingYet}
            keyOf={({ id }) => id}
            renderItem={(file) => (
              <FileListRow
                file={file}
                now={now}
                shown={isShown(file.id)}
                selection={selection}
                selectionActions={selectionMenu(selection, actions)}
              />
            )}
            spareEnd={wide ? 0 : buttonSpace}
          />
          {wide ? (
            <HeaderAction {...upload} />
          ) : (
            <FloatingButtons>
              <FloatingButton {...upload} />
            </FloatingButtons>
          )}
        </ListAndDetails>
      </DropZone>
    </View>
  );
}
