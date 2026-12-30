import { useIsFocused } from 'expo-router';
import { use } from 'react';

import { HasKeyboard } from '@/navigation/details/side';

import { useOneKeyStore } from './one-key-store';
import { hasPageKeys } from './page-keys';
import { usePlainKey, useShortcut } from './use-shortcut';

export function useNewKey(run: () => void, enabled = true): void {
  const hasKeyboard = use(HasKeyboard);
  const works = useIsFocused() && hasKeyboard && enabled;
  const inApp = hasPageKeys();
  const withOneKey = useOneKeyStore((state) => state.isOn);
  useShortcut('n', run, { enabled: works && inApp, whileTyping: false });
  usePlainKey('n', run, works && !inApp && withOneKey);
}
