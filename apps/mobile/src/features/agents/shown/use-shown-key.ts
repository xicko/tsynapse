import { showToast } from '@tsynapse/ui';

import { useShortcut } from '@/keyboard/use-shortcut';

import { afterShown, useShownWorkStore } from './shown-work';

function showNext() {
  const { value, label } = afterShown();
  useShownWorkStore.getState().show(value);
  showToast({ title: `Shown now: ${label.toLowerCase()}` });
}

export const useShownKey = (enabled: boolean) => useShortcut('o', showNext, { enabled });
