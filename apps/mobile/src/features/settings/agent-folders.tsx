import { t } from '@lingui/core/macro';
import { Button, confirm, SmoothHeight, Text } from '@tsynapse/ui';
import { FolderPlus, X } from '@tamagui/lucide-icons';
import { XStack, YStack } from 'tamagui';

import { WideButton } from '@/components/wide-button';
import type { DesktopShell } from '@/desktop/desktop-shell';

import { useDesktopAction } from './use-desktop-action';

type AgentFoldersProps = {
  readonly shell: DesktopShell;
  readonly folders: readonly string[];
  readonly isUsed: boolean;
};

const askToRemove = (folder: string) =>
  confirm({
    title: t`Remove ${folder}?`,
    message: t`Every agent that works in it ends immediately.`,
    confirmLabel: t`Remove`,
    icon: 'delete',
    because: 'lost',
  });

export function AgentFolders({ shell, folders, isUsed }: AgentFoldersProps) {
  const { busy, run } = useDesktopAction(t`Agent folders`);
  const remove = async (folder: string) => {
    if (isUsed && !(await askToRemove(folder))) return;
    run(() => shell.removeAgentFolder(folder));
  };
  return (
    <SmoothHeight>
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
              keepsFocus
              onPress={() => void remove(folder)}
            />
          </XStack>
        ))}
        <WideButton
          icon={FolderPlus}
          disabled={busy}
          keepsFocus
          onPress={() => run(shell.addAgentFolder)}
        >
          {t`Add a folder`}
        </WideButton>
      </YStack>
    </SmoothHeight>
  );
}
