import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { FolderInput } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

import { WideButton } from '@/components/wide-button';
import type { DesktopShell } from '@/desktop/desktop-shell';

import { OpenReceiveFolder } from './open-receive-folder';
import { useDesktopAction } from './use-desktop-action';

type ReceiveFolderProps = {
  readonly shell: DesktopShell;
  readonly folder: string;
};

export function ReceiveFolder({ shell, folder }: ReceiveFolderProps) {
  const { busy, run } = useDesktopAction(t`Folder for files`);
  return (
    <YStack gap="$0.5">
      <Text fontSize="$3" style={{ overflowWrap: 'anywhere' }}>
        {folder}
      </Text>
      <OpenReceiveFolder words={t`Open the folder`} />
      <WideButton
        icon={FolderInput}
        disabled={busy}
        onPress={() => run(() => shell.setReceive(true))}
      >
        {t`Another folder`}
      </WideButton>
    </YStack>
  );
}
