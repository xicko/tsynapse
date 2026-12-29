import { t } from '@lingui/core/macro';
import { FolderDown } from '@tamagui/lucide-icons';
import { oneOff, scale, Text } from '@tsynapse/ui';
import { View } from 'tamagui';

const cover = oneOff(0.9, 'the files below stay just visible');

export function DropHint() {
  return (
    <View
      position="absolute"
      t={0}
      b={0}
      l={0}
      r={0}
      z="$over"
      pointerEvents="none"
      items="center"
      justify="center"
      gap="$3"
      bg="$background"
      opacity={cover}
    >
      <FolderDown size={scale.size[9]} strokeWidth="$line.hairline" />
      <Text>{t`Drop to upload`}</Text>
    </View>
  );
}
