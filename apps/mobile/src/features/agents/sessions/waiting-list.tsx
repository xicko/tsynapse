import { t } from '@lingui/core/macro';
import type { AgentAttachment } from '@tsynapse/api';
import { Button, endGoesBelow, Text, textBeforeAnEnd } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';

import { describeAttachments } from '../attachments/attachment';

type WaitingRowProps = {
  readonly text: string;
  readonly attachments: readonly Pick<AgentAttachment, 'mediaType'>[];
  readonly busy?: boolean;
  readonly onTakeBack: () => void;
};

export function WaitingRow({ text, attachments, busy = false, onTakeBack }: WaitingRowProps) {
  const attached = describeAttachments(attachments);
  return (
    <XStack {...endGoesBelow} items="center" columnGap="$2">
      <YStack {...textBeforeAnEnd()}>
        {text ? (
          <PlainText fontSize="$2" color="$color" numberOfLines={2}>
            {text}
          </PlainText>
        ) : null}
        {attached ? (
          <Text fontSize="$2" color="$textMuted">
            {text ? t`With ${attached}` : attached}
          </Text>
        ) : null}
      </YStack>
      <Button
        aria-label={t`Take back: ${{ message: revealHidden(text.slice(0, 80)) || attached }}`}
        busy={busy}
        disabled={busy}
        onPress={onTakeBack}
      >
        {t`Take back`}
      </Button>
    </XStack>
  );
}

type WaitingListProps = { readonly title: string; readonly children: ReactNode };

export function WaitingList({ title, children }: WaitingListProps) {
  return (
    <YStack gap="$2" p="$3" rounded="$4" borderWidth="$line.hairline" borderColor="$borderColor">
      <Text role="status" fontSize="$2" fontWeight="600" color="$textMuted">
        {title}
      </Text>
      {children}
    </YStack>
  );
}
