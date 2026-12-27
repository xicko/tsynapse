import { t } from '@lingui/core/macro';
import { tellBlocked } from '@/components/tell-blocked';
import { findShell } from '@/desktop/shell';
import { openAddress } from '@/features/notes/open-address';

import type { NewTab } from './new-tab';

function blocked(): Promise<void> {
  tellBlocked('tab');
  return Promise.resolve();
}

export function newTab(): NewTab {
  if (findShell()) return { show: openAddress, close: () => undefined };
  const tab = window.open('about:blank', '_blank');
  if (!tab) return { show: blocked, close: () => undefined };
  tab.opener = null;
  tab.document.title = t`Opening the page…`;
  return {
    show: (address) => {
      tab.location.replace(address);
      return Promise.resolve();
    },
    close: () => tab.close(),
  };
}
