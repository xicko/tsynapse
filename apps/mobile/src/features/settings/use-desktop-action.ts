import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { useState } from 'react';

type DesktopAction = {
  readonly busy: boolean;
  readonly run: (action: () => Promise<void>) => void;
};

export function useDesktopAction(title: string): DesktopAction {
  const [busy, setBusy] = useState(false);

  async function perform(action: () => Promise<void>) {
    setBusy(true);
    try {
      await action();
    } catch (error) {
      const message = error instanceof Error ? error.message : t`Nothing was changed.`;
      showToast({ title, message, tone: 'error' });
    } finally {
      setBusy(false);
    }
  }

  return {
    busy,
    run: (action) => {
      if (!busy) void perform(action);
    },
  };
}
