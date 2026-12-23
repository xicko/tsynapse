import { useEffect, useState } from 'react';
import { AccessibilityInfo, Platform } from 'react-native';

import { useTerminalStore } from '../terminal-store';

export const canDetectScreenReader = Platform.OS !== 'web';

export function useScreenReader(): boolean {
  const chosen = useTerminalStore((state) => state.screenReader);
  const [detected, setDetected] = useState(false);

  useEffect(() => {
    if (!canDetectScreenReader) return undefined;
    let known = false;
    const change = AccessibilityInfo.addEventListener('screenReaderChanged', (enabled) => {
      known = true;
      setDetected(enabled);
    });
    void AccessibilityInfo.isScreenReaderEnabled().then((enabled) => {
      if (enabled && !known) setDetected(true);
    });
    return () => change.remove();
  }, []);

  return canDetectScreenReader ? detected : chosen;
}
