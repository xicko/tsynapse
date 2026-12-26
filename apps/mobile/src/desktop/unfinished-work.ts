import { useEffect } from 'react';
import { Platform } from 'react-native';

import { findSource } from '@/features/files/on-device/sources';
import { savedTransfers } from '@/features/files/transfers/saved-transfers';
import { useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { holdsTerminal } from '@/features/terminals/connection/held-terminals';

import { hasTypedText } from './typed-text';

function holdsChosenFile(): boolean {
  return savedTransfers().some(({ kind, id }) => kind === 'upload' && findSource(id) !== undefined);
}

function holdsUnsentNote(): boolean {
  return useWaitingStore.getState().notes.some(({ problem }) => problem === undefined);
}

export const hasUnsentText = (): boolean => hasTypedText(document);

export function hasUnfinishedWork(): boolean {
  const unfinished = [holdsChosenFile, holdsTerminal, holdsUnsentNote];
  return hasUnsentText() || unfinished.some((holds) => holds());
}

export function useKeepUnfinishedWork(isUnfinished = hasUnfinishedWork): void {
  useEffect(() => {
    if (Platform.OS !== 'web') return undefined;
    const askBeforeClosing = (event: Event) => {
      if (isUnfinished()) event.preventDefault();
    };
    window.addEventListener('beforeunload', askBeforeClosing);
    return () => window.removeEventListener('beforeunload', askBeforeClosing);
  }, [isUnfinished]);
}
