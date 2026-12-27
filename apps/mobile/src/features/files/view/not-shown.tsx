import { t } from '@lingui/core/macro';
import { Button, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import type { ViewKind } from './view-kind';

const words: Readonly<Record<ViewKind, string>> = {
  picture: t`This picture could not be shown here. A download still works.`,
  video: t`This video could not be shown here. A download still works.`,
  sound: t`This sound could not be shown here. A download still works.`,
  text: t`This text could not be shown here. A download still works.`,
  document: t`This document could not be shown here. A download still works.`,
};

type NotShownProps = { readonly what: ViewKind; readonly onRetry: () => void };

export function NotShown({ what, onRetry }: NotShownProps) {
  return (
    <YStack gap="$3" p="$4" bg="$field" rounded="$5" items="flex-start">
      <Text role="alert">{words[what]}</Text>
      <Button onPress={onRetry}>{t`Try again`}</Button>
    </YStack>
  );
}
