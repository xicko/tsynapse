import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import type { DesktopShell } from '@/desktop/desktop-shell';

import { takeFromShell } from './on-device/shell-files.web';
import { offerFiles } from './open-upload-sheet';

export async function offerFilesToSend(shell: DesktopShell): Promise<void> {
  try {
    const found = await takeFromShell(shell);
    if (found) offerFiles(found.files, found.problem);
  } catch {
    const message = t`Drop them into this window instead.`;
    showToast({ title: t`The files could not be opened`, message, tone: 'error' });
  }
}
