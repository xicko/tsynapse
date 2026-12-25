import { Card, Section } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { PlainText } from './text/plain-text-view';

type LeftOutRow = { readonly key: string; readonly title: string; readonly message: string };

type LeftOutProps = { readonly rows: readonly LeftOutRow[]; readonly label?: string };

export function LeftOut({ rows, label = 'Not shown above' }: LeftOutProps) {
  if (rows.length === 0) return null;
  return (
    <Section label={label}>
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
