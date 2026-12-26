import { Name } from '@tsynapse/ui';
import type { File } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { FileBadge, IconBadge } from './file-badge';

type FileRowProps = {
  readonly name: string;
  readonly mediaType?: string | undefined;
  readonly icon?: typeof File | undefined;
  readonly detail: string;
  readonly whole?: boolean;
  readonly children?: ReactNode;
};

export function FileRow({
  name,
  mediaType,
  icon: Icon,
  detail,
  whole = false,
  children,
}: FileRowProps) {
  return (
    <XStack items="center" gap="$3">
      {Icon ? <IconBadge icon={Icon} /> : <FileBadge name={name} mediaType={mediaType} />}
      <YStack flex={1} minW={0}>
        {whole ? (
          <Text fontWeight="500" select="text" wordWrap="break-word">
            {name}
          </Text>
        ) : (
          <Name fontWeight="500" lines={1}>
            {name}
          </Name>
        )}
        <Text fontSize="$2" color="$textMuted">
          {detail}
        </Text>
      </YStack>
      {children}
    </XStack>
  );
}
