import { useEffect } from 'react';
import { Platform } from 'react-native';

function askBeforeLeaving(event: BeforeUnloadEvent) {
  event.preventDefault();
}

export function useLeaveWarning(active: boolean): void {
  useEffect(() => {
    if (!active || Platform.OS !== 'web') return undefined;
    window.addEventListener('beforeunload', askBeforeLeaving);
    return () => window.removeEventListener('beforeunload', askBeforeLeaving);
  }, [active]);
}
