import type { ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { FileBadge } from './file-badge';

type FileRowProps = {
  readonly name: string;
  readonly mediaType?: string | undefined;
  readonly detail: string;
  readonly whole?: boolean;
  readonly children?: ReactNode;
};

export function FileRow({ name, mediaType, detail, whole = false, children }: FileRowProps) {
  return (
    <XStack items="center" gap="$3">
      <FileBadge name={name} mediaType={mediaType} />
      <YStack flex={1} minW={0}>
        {whole ? (
          <Text fontWeight="500" select="text" wordWrap="break-word">
            {name}
          </Text>
        ) : (
          <Text fontWeight="500" numberOfLines={1}>
            {name}
          </Text>
        )}
        <Text fontSize="$2" color="$textMuted">
          {detail}
        </Text>
      </YStack>
      {children}
    </XStack>
  );
}
