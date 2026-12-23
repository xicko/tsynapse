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

export function hasUnfinishedWork(): boolean {
  const unfinished = [holdsChosenFile, holdsTerminal, holdsUnsentNote];
  return hasTypedText(document) || unfinished.some((holds) => holds());
}

function askBeforeClosing(event: Event) {
  if (hasUnfinishedWork()) event.preventDefault();
}

export function useKeepUnfinishedWork(): void {
  useEffect(() => {
    if (Platform.OS !== 'web') return undefined;
    window.addEventListener('beforeunload', askBeforeClosing);
    return () => window.removeEventListener('beforeunload', askBeforeClosing);
  }, []);
}
