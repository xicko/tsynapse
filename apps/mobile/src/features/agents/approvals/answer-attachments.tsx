import { XStack, YStack } from 'tamagui';

import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import { useAttachments } from '../attachments/use-attachments';

export function AnswerAttachments({ draftName }: { readonly draftName: string }) {
  const { shown, add, remove, tryAgain } = useAttachments(draftName);
  return (
    <YStack gap="$2">
      <AttachedStrip shown={shown} onRemove={remove} onTryAgain={tryAgain} />
      <XStack>
        <AttachButton count={shown.length} onPicked={add} />
      </XStack>
    </YStack>
  );
}
