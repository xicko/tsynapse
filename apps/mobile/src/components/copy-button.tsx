import { t } from '@lingui/core/macro';
import { Button, type ButtonLook, IconButton, Row, SteadyCaption } from '@tsynapse/ui';
import { Check, Copy, X } from '@tamagui/lucide-icons';
import { useEffect, useState } from 'react';
import { View, XStack } from 'tamagui';

import { putInClipboard } from './copy-text';
import { onlyHeard } from './only-heard';
import { PlainText } from './plain-text-view';
import { QuietButton } from './quiet-button';

type Outcome = 'copied' | 'failed';

const shownFor = 1_600;
const icons = { copied: Check, failed: X };
const results = { copied: t`Copied`, failed: t`Could not copy` };

type CopyButtonProps = {
  readonly label: string;
  readonly text: string;
  readonly iconOnly?: boolean;
  readonly isSecret?: boolean;
  readonly look?: Extract<ButtonLook, 'primary' | 'outline'>;
};

export function useCopy(label: string, text: string, isSecret = false, lasts = shownFor) {
  const [outcome, setOutcome] = useState<Outcome>();

  useEffect(() => {
    if (outcome === undefined) return undefined;
    const timer = setTimeout(() => setOutcome(undefined), lasts);
    return () => clearTimeout(timer);
  }, [outcome, lasts]);

  const copy = () =>
    void putInClipboard(text, { isSecret }).then((copied) =>
      setOutcome(copied ? 'copied' : 'failed'),
    );

  return {
    outcome,
    caption: outcome === undefined ? label : results[outcome],
    icon: outcome === undefined ? Copy : icons[outcome],
    copy,
  };
}

type CopyRowProps = Pick<CopyButtonProps, 'label' | 'text'> & { readonly detail?: string };

export function CopyRow({ label, text, detail }: CopyRowProps) {
  const { caption, icon, copy } = useCopy(label, text);
  return <Row title={caption} detail={detail} icon={icon} trailing={null} onPress={copy} />;
}

export function CopyButton({ label, text, iconOnly = false, isSecret, look }: CopyButtonProps) {
  const { caption, icon, copy } = useCopy(label, text, isSecret);
  if (iconOnly) return <IconButton label={caption} icon={icon} onPress={copy} />;
  const others = [label, results.copied];
  if (look) {
    return (
      <Button look={look} aria-label={caption} onPress={copy}>
        <SteadyCaption icon={icon} shown={caption} others={others} />
      </Button>
    );
  }
  return (
    <QuietButton icon={icon} others={others} aria-label={caption} onPress={copy}>
      {caption}
    </QuietButton>
  );
}

const shortly = { copied: t`Copied`, failed: t({ message: 'Failed', context: 'copying a text' }) };
const tones = { copied: 'success', failed: 'danger' } as const;

type QuietCopyProps = Pick<CopyButtonProps, 'label' | 'text' | 'isSecret'> & {
  readonly atEnd?: boolean;
};

export function QuietCopy({ label, text, isSecret, atEnd = false }: QuietCopyProps) {
  const { outcome, caption, icon, copy } = useCopy(label, text, isSecret);
  const words = t`Copy`;
  return (
    <View shrink={0}>
      <QuietButton
        icon={icon}
        atEnd={atEnd}
        others={[words, ...Object.values(shortly)]}
        tone={outcome ? tones[outcome] : 'faint'}
        aria-label={caption}
        onPress={copy}
      >
        {outcome ? shortly[outcome] : words}
      </QuietButton>
      <Spoken role="status" onlyChanges {...onlyHeard}>
        {outcome ? <Text>{caption}</Text> : null}
      </Spoken>
    </View>
  );
}

export function CommandToCopy({ command }: { readonly command: string }) {
  return (
    <XStack items="center" gap="$2" paddingInlineStart="$3" rounded="$4" bg="$control">
      <PlainText code flex={1} minW={0} fontSize="$2">
        {command}
      </PlainText>
      <CopyButton iconOnly label={t`Copy the command`} text={command} />
    </XStack>
  );
}
