import { Button } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

const hour = 60 * 60;
const day = 24 * hour;

const choices = [
  { label: '1 hour', seconds: hour },
  { label: '1 day', seconds: day },
  { label: '3 days', seconds: 3 * day },
  { label: '1 week', seconds: 7 * day },
  { label: '30 days', seconds: 30 * day },
  { label: 'Never', seconds: undefined },
] as const;

export type KeepSeconds = number | undefined;

export const usualKeepSeconds: KeepSeconds = Platform.OS === 'web' ? undefined : 3 * day;

export function spanOf(keepSeconds: KeepSeconds): string | undefined {
  if (keepSeconds === undefined) return undefined;
  return choices.find(({ seconds }) => seconds === keepSeconds)?.label;
}

type KeepForProps = {
  readonly label: string;
  readonly value: KeepSeconds;
  readonly onChange: (seconds: KeepSeconds) => void;
};

export function KeepFor({ label: question, value, onChange }: KeepForProps) {
  return (
    <YStack gap="$2" role="radiogroup" aria-label={question}>
      <Text fontSize="$3" color="$textMuted">
        {question}
      </Text>
      <XStack flexWrap="wrap" gap="$2">
        {choices.map(({ label, seconds }) => (
          <Button
            key={label}
            role="radio"
            aria-label={label}
            aria-checked={seconds === value}
            look={seconds === value ? 'selected' : 'secondary'}
            px="$3"
            onPress={() => onChange(seconds)}
          >
            {label}
          </Button>
        ))}
      </XStack>
    </YStack>
  );
}
