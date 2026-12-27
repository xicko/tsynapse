import { holdsTypedText } from '@tsynapse/ui';
import { useEffect } from 'react';
import { Platform } from 'react-native';

import { isUnderWay, useAttachmentStore } from '@/features/agents/attachments/attachment-store';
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

const holdsAttachment = (): boolean => isUnderWay(useAttachmentStore.getState());

const holdsFile = (): boolean => holdsChosenFile() || holdsAttachment();

export const hasUnsentText = (): boolean => hasTypedText(document);

const isSending = (): boolean => holdsFile() || holdsUnsentNote();

export const hasUnfinishedWork = (): boolean => hasUnsentText() || holdsTerminal() || isSending();

export const holdsUnsentWork = (): boolean => holdsTypedText() || isSending();

const wouldLoseWork = (): boolean => holdsTypedText() || holdsFile();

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

export function useTellLostWork(): void {
  useEffect(() => {
    if (Platform.OS !== 'web') return undefined;
    const tell = (event: Event) => {
      if (wouldLoseWork()) event.preventDefault();
    };
    window.addEventListener('lose-work', tell);
    return () => window.removeEventListener('lose-work', tell);
  }, []);
}
