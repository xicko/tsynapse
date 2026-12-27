import { useEffect, useEffectEvent } from 'react';

import { readPaste } from '@/features/files/on-device/pasted-files';
import type { Bytes } from '@/features/terminals/connection/bytes';
import { isCovered, isTyping } from '@/keyboard/free-keys';

import { isShareable } from './clip-picture';

export function usePastedPicture(onPicture: (picture: Bytes) => void, mayTake: boolean): void {
  const take = useEffectEvent((event: ClipboardEvent) => {
    if (!mayTake || isCovered()) return;
    const files = readPaste(event.clipboardData, isTyping(event.target), new Date());
    const picture = files.length === 1 ? files[0]?.file : undefined;
    if (!picture || !isShareable(picture.type)) return;
    event.preventDefault();
    void picture.arrayBuffer().then((content) => onPicture(new Uint8Array(content)));
  });
  useEffect(() => {
    const onPaste = (event: ClipboardEvent) => take(event);
    window.addEventListener('paste', onPaste, { capture: true });
    return () => window.removeEventListener('paste', onPaste, { capture: true });
  }, []);
}
