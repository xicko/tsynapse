import { useEffect } from 'react';

import { findShell } from '@/desktop/shell';

export function usePanelLeaves(): void {
  useEffect(() => {
    const leaveUnlessTaken = (event: KeyboardEvent) => {
      if (!event.defaultPrevented) void findShell()?.hidePanel();
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setTimeout(leaveUnlessTaken, 0, event);
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, []);
}
