import { Button, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

type NotShownProps = { readonly what: string; readonly onRetry: () => void };

export function NotShown({ what, onRetry }: NotShownProps) {
  return (
    <YStack gap="$3" p="$4" bg="$field" rounded="$5" items="flex-start">
      <Text role="alert">{`This ${what} could not be shown here. A download still works.`}</Text>
      <Button onPress={onRetry}>Try again</Button>
    </YStack>
  );
}
