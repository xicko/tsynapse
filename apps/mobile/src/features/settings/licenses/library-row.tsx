import { ExternalLink } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { memo } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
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
        <XStack>
          <Button
            look="outline"
            icon={ExternalLink}
            aria-label={`Open the page of ${name}`}
            onPress={() => void openAddress(source)}
          >
            Open its page
          </Button>
        </XStack>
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
      <Button
        look="ghost"
        height="auto"
        minH={52}
        mx="$-2"
        px="$2"
        py="$2"
        justify="flex-start"
        aria-label={[name, terms].filter(Boolean).join(', ')}
        aria-expanded={open}
        onPress={() => onToggle(library)}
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
