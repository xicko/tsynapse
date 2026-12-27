import { holdsTypedText } from '@tsynapse/ui';
import type { QueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { AppState } from 'react-native';
import { tsynapseNative } from 'tsynapse-native';

import { useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { holdsTerminal } from '@/features/terminals/connection/held-terminals';
import { useHub } from '@/hub/hub-session';

import { ownRelease } from './own-release';

function wouldLoseWork(queryClient: QueryClient): boolean {
  const { notes } = useWaitingStore.getState();
  return (
    holdsTypedText() ||
    holdsTerminal() ||
    queryClient.isMutating() > 0 ||
    notes.some(({ problem }) => problem === undefined)
  );
}

export function AppUpdateWatch() {
  const { listen, queryClient } = useHub();

  useEffect(() => {
    const { updates } = tsynapseNative;
    if (!updates) return undefined;
    const tell = () => updates.setUnfinishedWork(wouldLoseWork(queryClient));
    tell();
    const looks = [
      AppState.addEventListener('change', tell),
      AppState.addEventListener('blur', tell),
    ];
    const stops = [
      useWaitingStore.subscribe(tell),
      queryClient.getMutationCache().subscribe(tell),
      listen({
        onEvent: () => undefined,
        onReady: ({ release }) => {
          if (release && release !== ownRelease()) updates.look();
        },
      }),
    ];
    return () => {
      for (const look of looks) look.remove();
      for (const stop of stops) stop();
      updates.setUnfinishedWork(false);
    };
  }, [listen, queryClient]);

  return null;
}
