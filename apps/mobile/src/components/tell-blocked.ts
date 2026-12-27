import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

const told = {
  tab: {
    title: t`The browser blocked the tab`,
    message: t`Allow tsynapse to open tabs, then press again.`,
  },
  window: {
    title: t`The browser blocked the window`,
    message: t`Allow tsynapse to open windows, then press again.`,
  },
};

export function tellBlocked(what: keyof typeof told): void {
  showToast({ ...told[what], tone: 'error' });
}
