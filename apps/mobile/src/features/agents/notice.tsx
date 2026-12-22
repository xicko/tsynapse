import { Text, YStack } from 'tamagui';

import { PlainText } from './text/plain-text-view';

type NoticeProps = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: 'warning' | 'error';
};

export function Notice({ title, message, tone = 'warning' }: NoticeProps) {
  const color = tone === 'error' ? '$red10' : '$orange10';
  return (
    <YStack
      role="alert"
      gap="$1"
      p="$3"
      rounded="$4"
      borderWidth={1}
      borderColor={tone === 'error' ? '$red8' : '$orange8'}
    >
      <Text fontWeight="600" color={color}>
        {title}
      </Text>
      {message ? (
        <PlainText fontSize="$2" color="$color11">
          {message}
        </PlainText>
      ) : null}
    </YStack>
  );
}
