import { Check, ClipboardCopy, X } from '@tamagui/lucide-icons';
import { setStringAsync } from 'expo-clipboard';
import { useEffect, useState } from 'react';
import { Button } from 'tamagui';

type Outcome = 'copied' | 'failed';

const shownFor = 2_000;
const icons = { copied: Check, failed: X };
const results = { copied: 'Copied', failed: 'Could not copy' };

type CopyButtonProps = {
  readonly label: string;
  readonly text: string;
  readonly iconOnly?: boolean;
  readonly align?: 'center' | 'flex-start';
};

export function CopyButton({ label, text, iconOnly = false, align = 'center' }: CopyButtonProps) {
  const [outcome, setOutcome] = useState<Outcome>();

  useEffect(() => {
    if (outcome === undefined) return undefined;
    const timer = setTimeout(() => setOutcome(undefined), shownFor);
    return () => clearTimeout(timer);
  }, [outcome]);

  const copy = () =>
    void setStringAsync(text).then(
      (copied) => setOutcome(copied ? 'copied' : 'failed'),
      () => setOutcome('failed'),
    );

  const caption = outcome === undefined ? label : results[outcome];
  return (
    <Button
      justify={align}
      {...(iconOnly ? { chromeless: true, width: 44, height: 44, p: 0 } : {})}
      aria-label={caption}
      icon={outcome === undefined ? ClipboardCopy : icons[outcome]}
      onPress={copy}
    >
      {iconOnly ? undefined : caption}
    </Button>
  );
}
