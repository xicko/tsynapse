import { t } from '@lingui/core/macro';
import { Card, Section, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

type LeftOutRow = { readonly key: string; readonly title: string; readonly message: string };

export function LeftOut({ rows }: { readonly rows: readonly LeftOutRow[] }) {
  if (rows.length === 0) return null;
  return (
    <Section label={t`Not shown`}>
      <Card gap="$3">
        {rows.map(({ key, title, message }) => (
          <YStack key={key} gap="$1">
            <Text fontWeight="600">{title}</Text>
            <PlainText fontSize="$2" color="$textMuted">
              {message}
            </PlainText>
          </YStack>
        ))}
      </Card>
    </Section>
  );
}

export const asSentence = (message: string) =>
  `${message.charAt(0).toUpperCase()}${message.slice(1)}.`;
