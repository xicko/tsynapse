import { t } from '@lingui/core/macro';
import { endGoesBelow, hasLargeLetters, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import type { Division } from './load-words';

const parts = [
  { name: 'agents', label: t`Agents`, color: '$accent', edge: '$accent', room: 3 },
  { name: 'others', label: t`Everything else`, color: '$textFaint', edge: '$textFaint', room: 4 },
  { name: 'free', label: t`Free`, color: '$borderColor', edge: '$textFaint', room: 3 },
] as const;

type DivisionBarProps = {
  readonly title: string;
  readonly whole: string;
  readonly division: Division;
};

export function DivisionBar({ title, whole, division }: DivisionBarProps) {
  return (
    <YStack gap="$2">
      <XStack {...endGoesBelow} columnGap="$3">
        <Text {...textBeforeAnEnd()} fontSize="$3" fontWeight="600">
          {title}
        </Text>
        <Text shrink={0} fontSize="$2" color="$textMuted">
          {whole}
        </Text>
      </XStack>
      <XStack height="$2.5" rounded="$round" overflow="hidden" gap="$0.5" aria-hidden>
        {parts.map(({ name, color }) =>
          division[name].percent > 0 ? (
            <View key={name} grow={division[name].percent} flexBasis={0} minW="$0.5" bg={color} />
          ) : null,
        )}
      </XStack>
      <XStack {...endGoesBelow} items="flex-end" columnGap="$3">
        {parts.map(({ name, label, color, edge, room }) => (
          <YStack key={name} grow={room} flexBasis={hasLargeLetters() ? 'auto' : 0} minW={0}>
            <XStack items="center" gap="$1.5">
              <View
                width="$2"
                height="$2"
                rounded="$round"
                borderWidth="$line.hairline"
                bg={color}
                borderColor={edge}
                aria-hidden
              />
              <Text shrink={1} fontSize="$2" color="$textMuted">
                {label}
              </Text>
            </XStack>
            <Text
              fontSize={name === 'agents' ? '$5' : '$3'}
              lineHeight="$4"
              fontWeight="600"
              fontVariant={['tabular-nums']}
            >
              {division[name].shown}
            </Text>
          </YStack>
        ))}
      </XStack>
    </YStack>
  );
}
