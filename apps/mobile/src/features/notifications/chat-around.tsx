import { t } from '@lingui/core/macro';
import type { ChatLine } from '@tsynapse/api';
import { Reveal, Text, TextPart } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { timeInDay } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useChat } from './answer-queries';

const mostLines = 4;

type Around = { readonly title: string; readonly lines: readonly ChatLine[] };

export function linesAround(chat: readonly ChatLine[], notificationId: string): Around {
  const place = chat.findIndex(({ id }) => id === notificationId);
  const later = chat.slice(place + 1);
  return later.length > 0
    ? { title: t`Later in this chat`, lines: later.slice(-mostLines) }
    : { title: t`Earlier in this chat`, lines: chat.slice(0, -1).slice(-mostLines) };
}

export function ChatAround({ notificationId }: { readonly notificationId: string }) {
  const { data } = useChat(notificationId);
  const now = useNow();
  const { title, lines } = linesAround(data?.items ?? [], notificationId);
  return (
    <Reveal open={lines.length > 0} inGap="$2">
      <YStack gap="$1">
        <Text role="heading" fontSize="$2" fontWeight="600">
          {title}
        </Text>
        {lines.map(({ id, sender, body, postedAt }) => (
          <Text key={id} fontSize="$2" numberOfLines={3} select="text">
            <TextPart fontSize="$2" color="$textMuted">
              {[timeInDay(postedAt, now), sender].filter(Boolean).join(' ')}
            </TextPart>
            {`  ${body}`}
          </Text>
        ))}
      </YStack>
    </Reveal>
  );
}
