import { Button, IconButton, Row, SteadyCaption } from '@tsynapse/ui';
import { Check, Copy, X } from '@tamagui/lucide-icons';
import { setStringAsync } from 'expo-clipboard';
import { useEffect, useState } from 'react';

import { putInClipboard } from '@/components/copy-text';

type Outcome = 'copied' | 'failed';

const shownFor = 2_000;
const icons = { copied: Check, failed: X };
const results = { copied: 'Copied', failed: 'Could not copy' };

type CopyButtonProps = {
  readonly label: string;
  readonly text: string;
  readonly iconOnly?: boolean;
  readonly isSecret?: boolean;
};

export function useCopy(label: string, text: string, isSecret = false) {
  const [outcome, setOutcome] = useState<Outcome>();

  useEffect(() => {
    if (outcome === undefined) return undefined;
    const timer = setTimeout(() => setOutcome(undefined), shownFor);
    return () => clearTimeout(timer);
  }, [outcome]);

  const copy = () =>
    void putInClipboard(text, { isSecret }).then((copied) =>
      setOutcome(copied ? 'copied' : 'failed'),
    );

  return {
    caption: outcome === undefined ? label : results[outcome],
    icon: outcome === undefined ? Copy : icons[outcome],
    copy,
  };
}

export function CopyRow({ label, text }: Pick<CopyButtonProps, 'label' | 'text'>) {
  const { caption, icon, copy } = useCopy(label, text);
  return <Row title={caption} icon={icon} trailing={null} onPress={copy} />;
}

export function CopyButton({ label, text, iconOnly = false, isSecret }: CopyButtonProps) {
  const { caption, icon, copy } = useCopy(label, text, isSecret);
  if (iconOnly) return <IconButton label={caption} icon={icon} onPress={copy} />;
  return (
    <Button aria-label={caption} onPress={copy}>
      <SteadyCaption icon={icon} shown={caption} others={[label, results.copied]} />
    </Button>
  );
}
