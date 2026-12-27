import { t } from '@lingui/core/macro';
import { FolderOpen } from '@tamagui/lucide-icons';

import { WideButton } from '@/components/wide-button';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';

import { useDesktopAction } from './use-desktop-action';

export function OpenReceiveFolder({ words }: { readonly words: string }) {
  const { busy, run } = useDesktopAction(t`Folder for files`);
  const shell = findShell();
  const receives = useDesktopStore(({ state }) => Boolean(state?.receiveFolder));
  if (!shell || !receives) return null;
  return (
    <WideButton icon={FolderOpen} disabled={busy} onPress={() => run(shell.openReceiveFolder)}>
      {words}
    </WideButton>
  );
}
