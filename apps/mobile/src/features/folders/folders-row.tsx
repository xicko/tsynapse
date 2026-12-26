import { FolderSync } from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useNodes } from '@/features/nodes/nodes-queries';

import { useFolders } from './folder-queries';
import { overviewOf } from './folder-text';

export const openFolders = () => router.push('/folders');

export function FoldersRow() {
  const { data: folders = [] } = useFolders();
  const { data: nodes = [] } = useNodes();
  return (
    <Row
      icon={FolderSync}
      title="Folders that stay equal"
      {...overviewOf(folders, nodes)}
      onPress={openFolders}
    />
  );
}
