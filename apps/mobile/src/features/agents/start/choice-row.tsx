import { Button } from '@tsynapse/ui';
import { CheckSquare, Circle, CircleDot, Square } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { PlainText } from '../text/plain-text-view';

const icons = {
  checkbox: { on: CheckSquare, off: Square },
  radio: { on: CircleDot, off: Circle },
} as const;

type ChoiceRowProps = {
  readonly kind: keyof typeof icons;
  readonly label: string;
  readonly explanation?: string;
  readonly code?: boolean;
  readonly chosen: boolean;
  readonly onPress: () => void;
  readonly children?: ReactNode;
};

export function ChoiceRow({
  kind,
  label,
  explanation,
  code = false,
  chosen,
  onPress,
  children,
}: ChoiceRowProps) {
  const Icon = icons[kind][chosen ? 'on' : 'off'];
  return (
    <Button
      look="ghost"
      height="auto"
      minH={44}
      p="$2"
      justify="flex-start"
      role={kind}
      aria-label={explanation ? `${label}. ${explanation}` : label}
      aria-checked={chosen}
      onPress={onPress}
    >
      <XStack flex={1} minW={0} items="center" gap="$3">
        <View width={20} shrink={0}>
          <Icon size={20} color={chosen ? '$accentText' : '$textMuted'} />
        </View>
        <YStack flex={1} minW={0}>
          <PlainText
            code={code}
            text="left"
            fontSize={code ? '$2' : '$4'}
            select="none"
            maxW="100%"
          >
            {label}
          </PlainText>
          {explanation ? (
            <Text text="left" fontSize="$2" color="$textMuted">
              {explanation}
            </Text>
          ) : null}
        </YStack>
        {children}
      </XStack>
    </Button>
  );
}
