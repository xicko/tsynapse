import { t } from '@lingui/core/macro';
import { Button, Text } from '@tsynapse/ui';
import { FolderPlus, X } from '@tamagui/lucide-icons';
import { XStack, YStack } from 'tamagui';

import { WideButton } from '@/components/wide-button';
import type { DesktopShell } from '@/desktop/desktop-shell';

import { useDesktopAction } from './use-desktop-action';

type AgentFoldersProps = {
  readonly shell: DesktopShell;
  readonly folders: readonly string[];
};

export function AgentFolders({ shell, folders }: AgentFoldersProps) {
  const { busy, run } = useDesktopAction(t`Agent folders`);
  return (
    <YStack gap="$0.5">
      {folders.map((folder) => (
        <XStack key={folder} items="center" gap="$2">
          <Text flex={1} fontSize="$3" style={{ overflowWrap: 'anywhere' }}>
            {folder}
          </Text>
          <Button
            look="ghost"
            icon={X}
            aria-label={t`Remove ${folder}`}
            disabled={busy}
            onPress={() => run(() => shell.removeAgentFolder(folder))}
          />
        </XStack>
      ))}
      <WideButton icon={FolderPlus} disabled={busy} onPress={() => run(shell.addAgentFolder)}>
        {t`Add a folder`}
      </WideButton>
    </YStack>
  );
}
