import { useEffect, useState } from 'react';
import { AccessibilityInfo } from 'react-native';

export function useScreenReader(): boolean {
  const [isOn, setIsOn] = useState(false);

  useEffect(() => {
    let known = false;
    const change = AccessibilityInfo.addEventListener('screenReaderChanged', (enabled) => {
      known = true;
      setIsOn(enabled);
    });
    void AccessibilityInfo.isScreenReaderEnabled().then((enabled) => {
      if (enabled && !known) setIsOn(true);
    });
    return () => change.remove();
  }, []);

  return isOn;
}
