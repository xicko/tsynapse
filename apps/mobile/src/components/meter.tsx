import { fullnessOf, Problem, ProgressBar } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

const colors = { calm: '$color', close: '$warningText', full: '$dangerText' } as const;

type MeterProps = {
  readonly name: string;
  readonly percent: number | undefined;
  readonly used?: string;
  readonly note: string;
  readonly warning?: string | undefined;
};

export function Meter({ name, percent = 0, used = `${percent}% used`, note, warning }: MeterProps) {
  return (
    <YStack gap="$1.5">
      <XStack justify="space-between" gap="$3">
        <Text shrink={1} minW={0} fontSize="$3">
          {name}
        </Text>
        <Text
          shrink={0}
          fontSize="$3"
          fontWeight="600"
          color={colors[fullnessOf(percent)]}
          fontVariant={['tabular-nums']}
        >
          {used}
        </Text>
      </XStack>
      <ProgressBar percent={percent} tone="used" />
      <Text fontSize="$2" color="$textMuted">
        {note}
      </Text>
      <Problem lasts tone="warning">
        {warning}
      </Problem>
    </YStack>
  );
}
