import { Button, IconButton, Row, SteadyCaption } from '@tsynapse/ui';
import { Check, ClipboardCopy, X } from '@tamagui/lucide-icons';
import { setStringAsync } from 'expo-clipboard';
import { useEffect, useState } from 'react';

type Outcome = 'copied' | 'failed';

const shownFor = 2_000;
const icons = { copied: Check, failed: X };
const results = { copied: 'Copied', failed: 'Could not copy' };

type CopyButtonProps = {
  readonly label: string;
  readonly text: string;
  readonly iconOnly?: boolean;
};

export function useCopy(label: string, text: string) {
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

  return {
    caption: outcome === undefined ? label : results[outcome],
    icon: outcome === undefined ? ClipboardCopy : icons[outcome],
    copy,
  };
}

export function CopyRow({ label, text }: Pick<CopyButtonProps, 'label' | 'text'>) {
  const { caption, icon, copy } = useCopy(label, text);
  return <Row title={caption} icon={icon} trailing={null} onPress={copy} />;
}

export function CopyButton({ label, text, iconOnly = false }: CopyButtonProps) {
  const { caption, icon, copy } = useCopy(label, text);
  if (iconOnly) return <IconButton label={caption} icon={icon} onPress={copy} />;
  return (
    <Button aria-label={caption} onPress={copy}>
      <SteadyCaption icon={icon} shown={caption} others={[label, results.copied]} />
    </Button>
  );
}
