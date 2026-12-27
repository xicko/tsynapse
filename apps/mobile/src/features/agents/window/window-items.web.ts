import { t } from '@lingui/core/macro';
import { AppWindow } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { tellBlocked } from '@/components/tell-blocked';
import { findShell } from '@/desktop/shell';
import { usesTouch } from '@/features/terminals/uses-touch';
import { showFailure } from '@/hub/show-failure';
import { isOwnWindow, windowOf } from '@/navigation/own-window.web';

const shape = 'popup,width=560,height=800';

function openInBrowser(sessionId: string): void {
  const opened = window.open('', windowOf(sessionId), shape);
  if (!opened) {
    tellBlocked('window');
    return;
  }
  if (!opened.location.href.includes(sessionId)) opened.location.replace(`/agents/${sessionId}`);
  opened.focus();
}

function openWindow(sessionId: string): void {
  const shell = findShell();
  if (!shell) openInBrowser(sessionId);
  else {
    shell
      .openSession(sessionId)
      .catch((failure: unknown) => showFailure(t`Could not open the window`, failure));
  }
}

export function windowItems(sessionId: string | undefined): readonly MenuItem[] {
  if (sessionId === undefined || usesTouch() || isOwnWindow()) return [];
  const run = () => openWindow(sessionId);
  return [{ name: 'window', label: t`Open in a new window`, icon: AppWindow, run }];
}
