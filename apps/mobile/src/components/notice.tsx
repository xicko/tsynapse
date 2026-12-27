import { Spoken, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import { PlainText } from '@/features/agents/text/plain-text-view';

type NoticeProps = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: 'warning' | 'error';
  readonly children?: ReactNode;
};

export function Notice({ title, message, tone = 'warning', children }: NoticeProps) {
  const color = tone === 'error' ? '$dangerText' : '$warningText';
  return (
    <Spoken
      role="alert"
      aria-live={tone === 'error' ? 'assertive' : 'polite'}
      gap={children ? '$2' : '$1'}
      p="$3"
      rounded="$4"
      borderWidth="$line.hairline"
      borderColor={tone === 'error' ? '$dangerBorder' : '$warningBorder'}
    >
      <Text fontWeight="600" color={color}>
        {title}
      </Text>
      {message ? (
        <PlainText fontSize="$2" color="$color">
          {message}
        </PlainText>
      ) : null}
      {children}
    </Spoken>
  );
}
