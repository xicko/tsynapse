import { t } from '@lingui/core/macro';
import { ExternalLink } from '@tamagui/lucide-icons';
import { QuietButton, Text } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { memo } from 'react';
import { YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { openAddress } from '@/features/notes/open-address';

import { withoutBrokenLines, type Library } from './read-list';

type LibraryRowProps = {
  readonly library: Library;
  readonly open: boolean;
  readonly onToggle: (library: Library) => void;
};

function Terms({ name, source, texts }: Library) {
  return (
    <YStack gap="$3" pt="$1" pb="$4">
      {source ? (
        <QuietActions more={t`More`}>
          <QuietButton
            icon={ExternalLink}
            aria-label={t`Open the page of ${name}`}
            onPress={() => void openAddress(source)}
          >
            {t`Open its page`}
          </QuietButton>
        </QuietActions>
      ) : null}
      {texts.map((text) => (
        <PlainText key={text} fontSize="$2" color="$textMuted">
          {withoutBrokenLines(text)}
        </PlainText>
      ))}
    </YStack>
  );
}

export const LibraryRow = memo(function LibraryRow({ library, open, onToggle }: LibraryRowProps) {
  const { name, terms } = library;
  return (
    <YStack borderBottomWidth="$line.hairline" borderColor="$borderColor">
      <FoldHead
        open={open}
        name={[name, terms].filter(Boolean).join(', ')}
        onToggle={() => onToggle(library)}
      >
        <Text fontSize="$3" color="$color">
          {name}
        </Text>
        {terms ? (
          <Text fontSize="$2" color="$textMuted">
            {terms}
          </Text>
        ) : null}
      </FoldHead>
      {open ? <Terms {...library} /> : null}
    </YStack>
  );
});
