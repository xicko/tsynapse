import { useEffect, useEffectEvent } from 'react';

import { isCovered } from '@/keyboard/free-keys';

const asked = 'close-view';

export function useCloseView(close: () => void, enabled: boolean): void {
  const run = useEffectEvent(close);
  useEffect(() => {
    if (!enabled) return undefined;
    const onAsked = (event: Event) => {
      if (isCovered()) return;
      event.preventDefault();
      run();
    };
    window.addEventListener(asked, onAsked);
    return () => window.removeEventListener(asked, onAsked);
  }, [enabled]);
}
