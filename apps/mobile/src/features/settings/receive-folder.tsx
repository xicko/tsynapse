import { Button } from '@tsynapse/ui';
import { FolderInput } from '@tamagui/lucide-icons';
import { Text, YStack } from 'tamagui';

import type { DesktopShell } from '@/desktop/desktop-shell';

import { OpenReceiveFolder } from './open-receive-folder';
import { useDesktopAction } from './use-desktop-action';

type ReceiveFolderProps = {
  readonly shell: DesktopShell;
  readonly folder: string;
};

export function ReceiveFolder({ shell, folder }: ReceiveFolderProps) {
  const { busy, run } = useDesktopAction('Folder for files');
  return (
    <YStack gap="$0.5">
      <Text pl="$3" fontSize="$3" style={{ overflowWrap: 'anywhere' }}>
        {folder}
      </Text>
      <OpenReceiveFolder />
      <Button
        justify="flex-start"
        icon={FolderInput}
        disabled={busy}
        onPress={() => run(() => shell.setReceive(true))}
      >
        Choose another folder
      </Button>
    </YStack>
  );
}
