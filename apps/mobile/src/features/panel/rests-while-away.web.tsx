import { focusManager } from '@tanstack/react-query';
import { RestsWhen } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';

import { useHub } from '@/hub/hub-session';

import { useWindowTurns } from './use-window-turns.web';

export function RestsWhileAway({ children }: { readonly children: ReactNode }) {
  const { events } = useHub();
  const [isAway, setIsAway] = useState(false);
  useWindowTurns(
    () => {
      setIsAway(false);
      events.start();
      focusManager.setFocused(true);
    },
    () => {
      setIsAway(true);
      events.stop();
      focusManager.setFocused(false);
    },
  );
  return <RestsWhen resting={isAway}>{children}</RestsWhen>;
}
