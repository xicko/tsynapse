import type { PageTab } from '@tsynapse/ui';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

type PartLinesProps<Name extends string> = {
  readonly parts: readonly PageTab<Name>[];
  readonly onOpen: (name: Name) => void;
};

export function PartLines<Name extends string>({ parts, onOpen }: PartLinesProps<Name>) {
  return (
    <YStack>
      {parts.map(({ name, label, icon: Icon, count = 0 }) => (
        <Reveal key={name} open={count > 0}>
          <Button
            look="ghost"
            width="100%"
            height="$7"
            px="$2"
            justify="flex-start"
            aria-label={`${label}, ${count}`}
            onPress={() => onOpen(name)}
          >
            <XStack flex={1} minW={0} items="center" gap="$3">
              <Icon size="$icon.standard" color="$textMuted" />
              <Text
                flex={1}
                minW={0}
                text="left"
                fontSize="$2"
                color="$textMuted"
                numberOfLines={1}
              >
                {label}
              </Text>
              <Text fontSize="$2" color="$textFaint" fontVariant={['tabular-nums']}>
                {count}
              </Text>
            </XStack>
          </Button>
        </Reveal>
      ))}
    </YStack>
  );
}
