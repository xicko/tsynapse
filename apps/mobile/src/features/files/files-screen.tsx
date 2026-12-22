import { Upload } from '@tamagui/lucide-icons';
import { showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { useWindowDimensions } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Button, View, YStack } from 'tamagui';

import { QueryList } from '@/queries/query-list';

import { DropZone } from './drop-zone';
import { FileCard } from './file-card';
import { FileSearch } from './file-search';
import { FileSpace } from './file-space';
import { useFiles } from './files-queries';
import type { ChosenFile } from './on-device/types';
import { TransfersPanel } from './transfers/transfers-panel';
import { useNow } from './use-now';
import { useSettled } from './use-settled';

const typingPause = 300;
const buttonSpace = 80;
const wideWindow = 720;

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
  const { width, fontScale } = useWindowDimensions();
  const now = useNow();
  const [typed, setTyped] = useState('');
  const search = useSettled(typed.trim(), typingPause);
  const nothingFound = {
    title: 'No file found',
    message: `No file name contains "${search}".`,
  };

  return (
    <View flex={1} bg="$background">
      <DropZone fill onFiles={openUploadSheet} onRefused={refuse}>
        <YStack p="$3" gap="$3">
          <FileSearch value={typed} onChange={setTyped} />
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
          themeInverse
          icon={<Upload size={20} />}
          aria-label="Upload files"
          onPress={() => openUploadSheet()}
        />
        <TransfersPanel />
        <QueryList
          query={useFiles(search)}
          loading="Loading files…"
          failed="Could not load files"
          empty={search ? nothingFound : nothingYet}
          keyOf={({ id }) => id}
          renderItem={(file) => <FileCard file={file} now={now} />}
          minColumnWidth={(width < wideWindow ? 180 : 240) * Math.max(1, fontScale)}
          bottomSpace={buttonSpace}
        />
      </DropZone>
    </View>
  );
}
