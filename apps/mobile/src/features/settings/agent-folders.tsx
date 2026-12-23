import { Button } from '@tsynapse/ui';
import { FolderPlus, X } from '@tamagui/lucide-icons';
import { Text, XStack, YStack } from 'tamagui';

import type { DesktopShell } from '@/desktop/desktop-shell';

import { useDesktopAction } from './use-desktop-action';

type AgentFoldersProps = {
  readonly shell: DesktopShell;
  readonly folders: readonly string[];
};

export function AgentFolders({ shell, folders }: AgentFoldersProps) {
  const { busy, run } = useDesktopAction('Agent folders');
  return (
    <YStack gap="$0.5">
      {folders.map((folder) => (
        <XStack key={folder} items="center" gap="$2" pl="$3">
          <Text flex={1} fontSize="$3" style={{ overflowWrap: 'anywhere' }}>
            {folder}
          </Text>
          <Button
            look="ghost"
            icon={X}
            aria-label={`Remove ${folder}`}
            disabled={busy}
            onPress={() => run(() => shell.removeAgentFolder(folder))}
          />
        </XStack>
      ))}
      <Button
        justify="flex-start"
        icon={FolderPlus}
        disabled={busy}
        onPress={() => run(shell.addAgentFolder)}
      >
        Add a folder for agents
      </Button>
    </YStack>
  );
}
