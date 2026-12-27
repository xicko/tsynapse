import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

export function openScreen(open: () => boolean) {
  if (open()) return;
  showToast({
    title: t`Could not open this screen`,
    message: t`Look for tsynapse in the settings of the phone.`,
    tone: 'error',
  });
}
