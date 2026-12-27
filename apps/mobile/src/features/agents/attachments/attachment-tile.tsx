import { t } from '@lingui/core/macro';
import { File, FileImage } from '@tamagui/lucide-icons';
import { reachable, readAsOne, scale, Text } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { formatBytes } from '@/features/files/file-facts';
import { kindOf } from '@/features/files/file-kind';
import { Picture } from '@/features/files/view/picture';
import { PictureViewer } from '@/features/files/view/picture-viewer';

import { isShown, type Attached } from './attachment';

const tallestFile = scale.size[10];

type AttachmentTileProps = {
  readonly attachment: Omit<Attached, 'key' | 'id'>;
  readonly address: string | undefined;
  readonly side: number;
  readonly bad?: boolean;
  readonly onOpen?: (() => void) | undefined;
  readonly children?: ReactNode;
};

type FileFaceProps = Pick<Attached, 'name' | 'sizeBytes'> & { readonly hasCross: boolean };

function FileFace({ name, sizeBytes, hasCross }: FileFaceProps) {
  return (
    <XStack flex={1} items="center" gap="$2" pl="$3" pr={hasCross ? '$6' : '$3'}>
      <File size="$icon.large" color="$textMuted" />
      <YStack flex={1} minW={0}>
        <PlainText fontSize="$2" numberOfLines={2}>
          {name}
        </PlainText>
        <Text fontSize="$1" color="$textMuted">
          {formatBytes(sizeBytes)}
        </Text>
      </YStack>
    </XStack>
  );
}

export function AttachmentTile({
  attachment: { name, mediaType, sizeBytes },
  address,
  side,
  bad = false,
  onOpen,
  children,
}: AttachmentTileProps) {
  const [open, setOpen] = useState(false);
  const [broken, setBroken] = useState<string>();
  const isPicture = kindOf(name, mediaType) === 'image';
  const shown = isShown(mediaType) && address !== broken ? address : undefined;
  const look = shown ? () => setOpen(true) : onOpen;
  const pressing = look
    ? {
        ...reachable,
        role: 'button' as const,
        'aria-label': shown ? t`Look at ${name}` : t`Open the page ${name}`,
        cursor: 'pointer' as const,
        onPress: look,
      }
    : { ...readAsOne, 'aria-label': name };
  return (
    <View
      height={isPicture ? side : Math.min(side, tallestFile)}
      width={isPicture ? side : side * 2.25}
      rounded="$4"
      borderWidth="$line.hairline"
      borderColor={bad ? '$dangerBorder' : '$borderColor'}
      bg="$field"
      overflow="hidden"
    >
      <View flex={1} items="center" justify="center" {...pressing}>
        {isPicture ? (
          <FileImage size="$icon.large" color="$textMuted" />
        ) : (
          <FileFace name={name} sizeBytes={sizeBytes} hasCross={Boolean(children)} />
        )}
        {shown ? (
          <Picture address={shown} label="" fit="cover" onFailed={() => setBroken(shown)} />
        ) : null}
      </View>
      {children}
      {open && shown ? (
        <PictureViewer address={shown} name={name} onClose={() => setOpen(false)} />
      ) : null}
    </View>
  );
}
