import { showToast } from '@tsynapse/ui';

import { findShell } from '@/desktop/shell';
import { openAddress } from '@/features/notes/open-address';

import type { NewTab } from './new-tab';

function tellBlocked(): Promise<void> {
  showToast({
    title: 'The browser blocked the tab',
    message: 'Allow tsynapse to open tabs, then press again.',
    tone: 'error',
  });
  return Promise.resolve();
}

export function newTab(): NewTab {
  if (findShell()) return { show: openAddress, close: () => undefined };
  const tab = window.open('about:blank', '_blank');
  if (!tab) return { show: tellBlocked, close: () => undefined };
  tab.opener = null;
  tab.document.title = 'Opening the page…';
  return {
    show: (address) => {
      tab.location.replace(address);
      return Promise.resolve();
    },
    close: () => tab.close(),
  };
}
