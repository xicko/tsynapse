import { Upload } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons, SearchField, showToast } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn } from '@/components/page-column';
import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { DropZone } from './drop-zone';
import { FileListRow } from './file-list-row';
import { FileSpace } from './file-space';
import { useFiles } from './files-queries';
import type { ChosenFile } from './on-device/types';
import { TransfersPanel } from './transfers/transfers-panel';

const buttonSpace = 80;

const nothingYet = {
  title: 'No files yet',
  message: 'Upload a file, and every device on your tailnet can download it here.',
};

function openUploadSheet(files: readonly ChosenFile[] = []) {
  void SheetManager.show('upload-sheet', { payload: files });
}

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
  useItemToOpen((fileId) => void SheetManager.show('file-sheet', { payload: { fileId } }));
  const nothingFound = {
    title: 'No file found',
    message: `No file name contains "${search}".`,
  };

  return (
    <View flex={1} bg="$background">
      <DropZone fill onFiles={openUploadSheet} onRefused={refuse}>
        <PageColumn kind="list" pb="$2" gap="$3">
          <XStack>
            <SearchField label="Search files" value={typed} onChange={setTyped} />
          </XStack>
          <FileSpace />
        </PageColumn>
        <TransfersPanel />
        <GroupedList
          query={useFiles(search)}
          loading="Loading files…"
          failed="Could not load files"
          empty={search ? nothingFound : nothingYet}
          keyOf={({ id }) => id}
          renderItem={(file) => <FileListRow file={file} now={now} />}
          spareEnd={wide ? 0 : buttonSpace}
        />
        {wide ? (
          <HeaderAction {...upload} />
        ) : (
          <FloatingButtons>
            <FloatingButton {...upload} />
          </FloatingButtons>
        )}
      </DropZone>
    </View>
  );
}
