import { Upload } from '@tamagui/lucide-icons';
import { Button, SearchField, showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { View, XStack, YStack } from 'tamagui';

import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { readingWidth } from '@/queries/feed-list';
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

function refuse(problem: string) {
  showToast({ title: 'Not uploaded', message: problem, tone: 'error' });
}

export function FilesScreen() {
  const now = useNow();
  const [typed, setTyped] = useState('');
  const search = useSettled(typed.trim());
  useItemToOpen((fileId) => void SheetManager.show('file-sheet', { payload: { fileId } }));
  const nothingFound = {
    title: 'No file found',
    message: `No file name contains "${search}".`,
  };

  return (
    <View flex={1} bg="$background">
      <DropZone fill onFiles={openUploadSheet} onRefused={refuse}>
        <YStack p="$4" pb="$2" gap="$3" width="100%" maxW={readingWidth} self="center">
          <XStack>
            <SearchField label="Search files" value={typed} onChange={setTyped} />
          </XStack>
          <FileSpace />
        </YStack>
        <Button
          position="absolute"
          z={1}
          r={24}
          b={24}
          width={48}
          height={48}
          p={0}
          look="primary"
          icon={<Upload size={20} />}
          aria-label="Upload files"
          onPress={() => openUploadSheet()}
        />
        <TransfersPanel />
        <GroupedList
          query={useFiles(search)}
          loading="Loading files…"
          failed="Could not load files"
          empty={search ? nothingFound : nothingYet}
          keyOf={({ id }) => id}
          renderItem={(file) => <FileListRow file={file} now={now} />}
          spareEnd={buttonSpace}
        />
      </DropZone>
    </View>
  );
}
