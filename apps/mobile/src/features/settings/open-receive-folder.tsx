import { FolderOpen } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';

import { useDesktopAction } from './use-desktop-action';

export function OpenReceiveFolder() {
  const { busy, run } = useDesktopAction('Folder for files');
  const shell = findShell();
  const receives = useDesktopStore(({ state }) => Boolean(state?.receiveFolder));
  if (!shell || !receives) return null;
  return (
    <Button
      justify="flex-start"
      icon={FolderOpen}
      disabled={busy}
      onPress={() => run(shell.openReceiveFolder)}
    >
      Open the folder for files
    </Button>
  );
}
