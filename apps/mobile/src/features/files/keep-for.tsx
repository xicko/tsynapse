import { Platform } from 'react-native';
import { Button, Text, XStack, YStack } from 'tamagui';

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

type KeepForProps = {
  readonly value: KeepSeconds;
  readonly onChange: (seconds: KeepSeconds) => void;
};

export function KeepFor({ value, onChange }: KeepForProps) {
  return (
    <YStack gap="$2" role="radiogroup" aria-label="Delete from the hub after">
      <Text fontSize="$3" color="$color9">
        Delete from the hub after
      </Text>
      <XStack flexWrap="wrap" gap="$2">
        {choices.map(({ label, seconds }) => (
          <Button
            key={label}
            role="radio"
            aria-label={label}
            aria-checked={seconds === value}
            themeInverse={seconds === value}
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
