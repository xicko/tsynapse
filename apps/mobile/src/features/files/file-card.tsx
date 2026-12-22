import type { File as HubFile } from '@tsynapse/api';
import { Pressable } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { exactTime, expiryOf, formatBytes, timeAgo } from './file-facts';
import { FileBadge } from './file-badge';

const fill = { flexGrow: 1 } as const;

type FileCardProps = {
  readonly file: HubFile;
  readonly now: number;
};

export function FileCard({ file, now }: FileCardProps) {
  const { id, name, mediaType, sizeBytes, createdAt } = file;
  const expiry = expiryOf(file, now);
  const size = formatBytes(sizeBytes);
  const added = timeAgo(createdAt, now);
  return (
    <Pressable
      style={fill}
      role="button"
      aria-label={[name, size, added, expiry].filter(Boolean).join(', ')}
      onPress={() => void SheetManager.show('file-sheet', { payload: { fileId: id } })}
    >
      {({ pressed }) => (
        <YStack
          grow={1}
          p="$3"
          gap="$3"
          rounded={8}
          bg={pressed ? '$color4' : '$color2'}
          hoverStyle={{ bg: '$color3' }}
        >
          <FileBadge name={name} mediaType={mediaType} />
          <YStack gap="$1">
            <Text text="left" fontWeight="600" numberOfLines={2} wordWrap="break-word">
              {name}
            </Text>
            {expiry ? (
              <Text text="left" fontSize="$2" fontWeight="500" color="$red9">
                {expiry}
              </Text>
            ) : null}
            <Text text="left" fontSize="$3" color="$color9" numberOfLines={1}>
              {size}
            </Text>
            <Text text="left" fontSize="$2" color="$color9" numberOfLines={2}>
              {`${exactTime(createdAt, now)} (${added})`}
            </Text>
          </YStack>
        </YStack>
      )}
    </Pressable>
  );
}
