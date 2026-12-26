import { Button } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

type PanelNoticeProps = {
  readonly title: string;
  readonly message: string;
  readonly action?: { readonly label: string; readonly run: () => void };
};

export function PanelNotice({ title, message, action }: PanelNoticeProps) {
  return (
    <YStack flex={1} items="center" justify="center" gap="$3" px="$6">
      <Text role="heading" fontSize="$4" fontWeight="600" text="center">
        {title}
      </Text>
      <Text fontSize="$3" color="$textMuted" text="center">
        {message}
      </Text>
      {action ? (
        <Button look="outline" onPress={action.run}>
          {action.label}
        </Button>
      ) : null}
    </YStack>
  );
}
