import { FolderOpen } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { WideButton } from '@/components/wide-button';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';

import { useDesktopAction } from './use-desktop-action';

export function OpenReceiveFolder() {
  const { busy, run } = useDesktopAction('Folder for files');
  const shell = findShell();
  const receives = useDesktopStore(({ state }) => Boolean(state?.receiveFolder));
  if (!shell || !receives) return null;
  return (
    <WideButton icon={FolderOpen} disabled={busy} onPress={() => run(shell.openReceiveFolder)}>
      {words}
    </WideButton>
  );
}
