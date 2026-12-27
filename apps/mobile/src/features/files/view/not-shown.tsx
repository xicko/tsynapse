import { t } from '@lingui/core/macro';
import { Button, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

type NotShownProps = { readonly onRetry: () => void };

export function NotShown({ onRetry }: NotShownProps) {
  return (
    <YStack gap="$3" p="$4" bg="$field" rounded="$5" items="flex-start">
      <Text role="alert">{t`This could not be shown here. A download still works.`}</Text>
      <Button onPress={onRetry}>{t`Try again`}</Button>
    </YStack>
  );
}
