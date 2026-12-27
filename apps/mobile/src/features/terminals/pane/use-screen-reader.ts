import { useScreenReader as useFoundScreenReader } from '@tsynapse/ui';
import { Platform } from 'react-native';

import { useTerminalStore } from '../terminal-store';

export const canDetectScreenReader = Platform.OS !== 'web';

export function useScreenReader(): boolean {
  const chosen = useTerminalStore((state) => state.screenReader);
  const found = useFoundScreenReader();
  return canDetectScreenReader ? found : chosen;
}
