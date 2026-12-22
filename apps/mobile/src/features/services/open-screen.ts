import { showToast } from '@tsynapse/ui';

export function openScreen(open: () => boolean) {
  if (open()) return;
  showToast({
    title: 'This screen could not be opened',
    message: 'Look for tsynapse in the settings of the phone.',
    tone: 'error',
  });
}
