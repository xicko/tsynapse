import { Folder } from '@tamagui/lucide-icons';
import {
  Button,
  ChosenMark,
  menuTrigger,
  Name,
  Row,
  scale,
  Text,
  type MenuItem,
} from '@tsynapse/ui';
import { View, YStack } from 'tamagui';

import { badgeSize, FileBadge, IconBadge } from '../files/file-badge';
import { Picture } from '../files/view/picture';

import { sizeOf, useFactsOf } from './entry-text';
import { useThumbnail } from './explorer-queries';
import type { Entry } from './provider';
import { opensAsFolder, type Spot } from './spot';

const markSize = scale.size[4];

type EntryProps = {
  readonly entry: Entry;
  readonly spot: Spot;
  readonly chosen: boolean | undefined;
  readonly actions: readonly MenuItem[];
  readonly onPress: (event: unknown) => void;
};

export function EntryRow({ entry, spot, chosen, actions, onPress }: EntryProps) {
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
        chosen ? (
          <ChosenMark size={badgeSize} />
        ) : opensAsFolder(entry) ? (
          <IconBadge icon={Folder} />
        ) : (
          <FileBadge name={name} picture={picture} />
        )
      }
      trailing={null}
      chosen={chosen}
      actions={actions}
      onPress={onPress}
    />
  );
}

export function EntryTile({ entry, spot, chosen, actions, onPress }: EntryProps) {
  const picture = useThumbnail(spot, entry);
  const { name } = entry;
  const size = sizeOf(entry);
  const isFolder = opensAsFolder(entry);
  return (
    <Button
      look={chosen ? 'selected' : 'ghost'}
      {...menuTrigger(name, actions)}
      aria-pressed={chosen}
      height="auto"
      p="$1"
      aria-label={[name, size].filter(Boolean).join(', ')}
      onPress={onPress}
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
          {chosen ? (
            <View position="absolute" t="$1.5" r="$1.5">
              <ChosenMark size={markSize} />
            </View>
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
