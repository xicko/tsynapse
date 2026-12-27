import { showToast } from '@tsynapse/ui';

export function tellBlocked(what: 'tab' | 'window'): void {
  showToast({
    title: `The browser blocked the ${what}`,
    message: `Allow tsynapse to open ${what}s, then press again.`,
    tone: 'error',
  });
}
