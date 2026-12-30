import { scale, Spoken, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack } from 'tamagui';

const roomForText = scale.size[12];

type ActionLineProps = {
  readonly title: string;
  readonly detail?: string;
  readonly children: ReactNode;
};

export function ActionLine({ title, detail, children }: ActionLineProps) {
  return (
    <XStack items="center" flexWrap="wrap" columnGap="$3" rowGap="$2">
      <Spoken role="status" grow={1} shrink={0} flexBasis={roomForText} minW={0} maxW="100%">
        <Text fontSize="$2" fontWeight="600" numberOfLines={2}>
          {title}
        </Text>
        {detail ? (
          <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
            {detail}
          </Text>
        ) : null}
      </Spoken>
      <XStack flexWrap="wrap" gap="$2" maxW="100%">
        {children}
      </XStack>
    </XStack>
  );
}
