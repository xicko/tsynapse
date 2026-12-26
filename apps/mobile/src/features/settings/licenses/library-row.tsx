import { ChevronDown, ChevronRight, ExternalLink } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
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
  const Chevron = open ? ChevronDown : ChevronRight;
  return (
    <YStack borderBottomWidth={1} borderColor="$borderColor">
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
        <XStack flex={1} minW={0} items="center" gap="$2">
          <Chevron size={18} color="$textMuted" />
          <YStack flex={1} minW={0} items="flex-start">
            <Text maxW="100%" fontSize="$3" color="$color" text="left">
              {name}
            </Text>
            {terms ? (
              <Text maxW="100%" fontSize="$2" color="$textMuted" text="left">
                {terms}
              </Text>
            ) : null}
          </YStack>
        </XStack>
      </Button>
      {open ? <Terms {...library} /> : null}
    </YStack>
  );
});
