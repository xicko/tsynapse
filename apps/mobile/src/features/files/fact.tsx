import { Text, YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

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

export function Failure({ error }: { readonly error: unknown }) {
  if (!error) return null;
  return (
    <Text role="alert" fontSize="$3" color="$dangerText">
      {failureMessage(error)}
    </Text>
  );
}
