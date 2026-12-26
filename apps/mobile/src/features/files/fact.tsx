import { Text, YStack } from 'tamagui';

type FactProps = { readonly label: string; readonly value: string | undefined };

export function Fact({ label, value }: FactProps) {
  if (!value) return null;
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted">
        {label}
      </Text>
      <Text select="text" wordWrap="break-word">
        {value}
      </Text>
    </YStack>
  );
}
