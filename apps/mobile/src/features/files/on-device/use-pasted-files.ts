import { useEffect, useEffectEvent } from 'react';

import { isTyping } from '@/keyboard/free-keys';

import { readPaste } from './pasted-files';
import { chosenAs } from './sources.web';
import type { ChosenFile } from './types';

type OnFiles = (files: readonly ChosenFile[]) => void;

export function usePastedFiles(onFiles: OnFiles, mayTake: () => boolean): void {
  const take = useEffectEvent((event: ClipboardEvent) => {
    if (event.defaultPrevented || !mayTake()) return;
    const files = readPaste(event.clipboardData, isTyping(event.target), new Date());
    if (files.length === 0) return;
    event.preventDefault();
    onFiles(files.map(chosenAs));
  });
  useEffect(() => {
    const onPaste = (event: ClipboardEvent) => take(event);
    window.addEventListener('paste', onPaste);
    return () => window.removeEventListener('paste', onPaste);
  }, []);
}
