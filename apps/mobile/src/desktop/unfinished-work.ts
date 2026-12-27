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

export const isSending = (): boolean => holdsChosenFile() || holdsUnsentNote();

export const hasUnfinishedWork = (): boolean => hasUnsentText() || holdsTerminal() || isSending();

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
