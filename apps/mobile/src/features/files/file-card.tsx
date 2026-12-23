import type { File as HubFile } from '@tsynapse/api';
import { Pressable } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { deliveryOf, exactTime, expiryOf, formatBytes, timeAgo } from './file-facts';
import { FileBadge } from './file-badge';
import { useDeviceName } from './files-queries';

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
  const delivery = deliveryOf(file, useDeviceName(file.recipientId));
  return (
    <Pressable
      style={fill}
      role="button"
      aria-label={[name, size, added, expiry, delivery].filter(Boolean).join(', ')}
      onPress={() => void SheetManager.show('file-sheet', { payload: { fileId: id } })}
    >
      {({ pressed }) => (
        <YStack
          grow={1}
          p="$3"
          gap="$3"
          rounded="$5"
          borderWidth={1}
          borderColor="$borderColor"
          bg={pressed ? '$surfacePress' : '$surface'}
          hoverStyle={{ bg: '$surfaceHover' }}
        >
          <FileBadge name={name} mediaType={mediaType} />
          <YStack gap="$1">
            <Text text="left" fontWeight="600" numberOfLines={2} wordWrap="break-word">
              {name}
            </Text>
            {expiry ? (
              <Text text="left" fontSize="$2" fontWeight="500" color="$dangerText">
                {expiry}
              </Text>
            ) : null}
            {delivery ? (
              <Text text="left" fontSize="$2" fontWeight="500" numberOfLines={2}>
                {delivery}
              </Text>
            ) : null}
            <Text text="left" fontSize="$3" color="$textMuted" numberOfLines={1}>
              {size}
            </Text>
            <Text text="left" fontSize="$2" color="$textMuted" numberOfLines={2}>
              {`${exactTime(createdAt, now)} (${added})`}
            </Text>
          </YStack>
        </YStack>
      )}
    </Pressable>
  );
}
