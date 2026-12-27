import { t } from '@lingui/core/macro';
import { FolderDown } from '@tamagui/lucide-icons';
import { oneOff, scale, Text } from '@tsynapse/ui';
import { View } from 'tamagui';

import type { DropZoneProps } from './drop-zone';
import { chosenAs } from './on-device/sources.web';
import { useDropped } from './on-device/use-dropped';
import { usePastedFiles } from './on-device/use-pasted-files';

const cover = oneOff(0.9, 'the files below stay just visible');
const fitting = { position: 'relative' } as const;

const always = () => true;

function DropHint() {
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

export function DropZone({ onFiles, onRefused, children }: DropZoneProps) {
  usePastedFiles(onFiles, always);
  const { isOver, area } = useDropped({
    onDropped: ({ files, problem }) => {
      if (files.length > 0) onFiles(files.map(chosenAs));
      if (problem) onRefused(problem);
    },
  });

  return (
    <div style={fitting} {...area}>
      {children}
      {isOver ? <DropHint /> : null}
    </div>
  );
}
