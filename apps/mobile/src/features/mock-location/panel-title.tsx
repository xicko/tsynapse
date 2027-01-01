import { Spoken, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack } from 'tamagui';

type PanelTitleProps = {
  readonly title: string;
  readonly detail: string | undefined;
  readonly about?: string | undefined;
  readonly children?: ReactNode;
};

export function PanelTitle({ title, detail, about, children }: PanelTitleProps) {
  return (
    <XStack items="center" gap="$2" minH="$8">
      <Spoken role="status" flex={1} minW={0}>
        <Text fontSize="$5" fontWeight="600" numberOfLines={1} fontVariant={['tabular-nums']}>
          {title}
        </Text>
        {detail ? (
          <Text fontSize="$2" color="$textMuted" numberOfLines={2} fontVariant={['tabular-nums']}>
            {detail}
          </Text>
        ) : null}
        {about ? (
          <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
            {about}
          </Text>
        ) : null}
      </Spoken>
      {children}
    </XStack>
  );
}
