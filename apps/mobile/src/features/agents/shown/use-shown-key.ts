import { showToast } from '@tsynapse/ui';
import { use } from 'react';

import { useShortcut } from '@/keyboard/use-shortcut';
import { HasKeyboard } from '@/navigation/details/side';

import { afterShown, useShownWorkStore } from './shown-work';

function showNext() {
  const { value, told } = afterShown();
  useShownWorkStore.getState().show(value);
  showToast({ title: told });
}

export function useShownKey(enabled: boolean): void {
  useShortcut('o', showNext, { enabled: use(HasKeyboard) && enabled });
}
