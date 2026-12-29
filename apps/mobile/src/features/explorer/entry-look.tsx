import { Folder } from '@tamagui/lucide-icons';
import { Button, Name, Row, scale, Text } from '@tsynapse/ui';
import { View, YStack } from 'tamagui';

import { FileBadge, IconBadge } from '../files/file-badge';
import { Picture } from '../files/view/picture';

import { sizeOf, useFactsOf } from './entry-text';
import { useThumbnail } from './explorer-queries';
import type { Entry } from './provider';
import { opensAsFolder, type Spot } from './spot';

type EntryProps = {
  readonly entry: Entry;
  readonly spot: Spot;
  readonly onOpen: () => void;
};

export function EntryRow({ entry, spot, onOpen }: EntryProps) {
  const picture = useThumbnail(spot, entry);
  const facts = useFactsOf(entry);
  const { name } = entry;
  return (
    <Row
      title={name}
      titleLines={1}
      detail={facts}
      detailLines={1}
      leading={
        opensAsFolder(entry) ? (
          <IconBadge icon={Folder} />
        ) : (
          <FileBadge name={name} picture={picture} />
        )
      }
      trailing={null}
      onPress={onOpen}
    />
  );
}

export function EntryTile({ entry, spot, onOpen }: EntryProps) {
  const picture = useThumbnail(spot, entry);
  const { name } = entry;
  const size = sizeOf(entry);
  const isFolder = opensAsFolder(entry);
  return (
    <Button
      look="ghost"
      height="auto"
      p="$1"
      aria-label={[name, size].filter(Boolean).join(', ')}
      onPress={onOpen}
    >
      <YStack flex={1} minW={0} gap="$1" items="center">
        <View
          width="100%"
          aspectRatio={1}
          rounded="$4"
          overflow="hidden"
          bg={isFolder ? '$infoSurface' : '$field'}
          items="center"
          justify="center"
        >
          {isFolder ? <Folder size={scale.size[7]} color="$infoText" /> : <FileBadge name={name} />}
          {picture ? (
            <Picture address={picture} label="" fit="cover" onFailed={() => undefined} />
          ) : null}
        </View>
        <Name fontSize="$1" lines={2} text="center">
          {name}
        </Name>
        <Text fontSize="$0.5" color="$textMuted" numberOfLines={1}>
          {size}
        </Text>
      </YStack>
    </Button>
  );
}
