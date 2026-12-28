import { useEffect, useState } from 'react';
import type { NfcTags } from 'tsynapse-native';

import { troubles } from './tag-words';
import { useNfcIsOff } from './use-nfc';

export type StickerStep =
  | { readonly name: 'waits'; readonly trouble?: string }
  | { readonly name: 'asks'; readonly holdsTag: boolean }
  | { readonly name: 'done' };

async function writeUntilDecided(
  nfc: NfcTags,
  code: string,
  overwrite: boolean,
  onTrouble: (trouble: string) => void,
): Promise<StickerStep | null> {
  for (;;) {
    const result = await nfc.write(code, overwrite);
    if (result === null) return null;
    if (result === 'done') return { name: 'done' };
    if (result === 'holds-tag') return { name: 'asks', holdsTag: true };
    if (result === 'holds-other') return { name: 'asks', holdsTag: false };
    onTrouble(troubles[result]);
  }
}

export function useSticker(nfc: NfcTags, code: string, onWritten: () => void) {
  const [step, setStep] = useState<StickerStep>({ name: 'waits' });
  const [attempt, setAttempt] = useState({ overwrite: false });
  const isOff = useNfcIsOff();
  const [wasOff, setWasOff] = useState(isOff);
  if (isOff !== wasOff) {
    setWasOff(isOff);
    if (!isOff && step.name === 'waits') setAttempt({ ...attempt });
  }

  useEffect(() => {
    const showTrouble = (trouble: string) => setStep({ name: 'waits', trouble });
    writeUntilDecided(nfc, code, attempt.overwrite, showTrouble).then(
      (next) => {
        if (next?.name === 'done') onWritten();
        if (next) setStep(next);
      },
      () => showTrouble(troubles.failed),
    );
  }, [nfc, code, attempt, onWritten]);

  useEffect(() => () => void nfc.stop(), [nfc]);

  return {
    step,
    go: (overwrite: boolean) => {
      setStep({ name: 'waits' });
      setAttempt({ overwrite });
    },
  };
}
