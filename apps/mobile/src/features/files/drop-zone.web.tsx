import { t } from '@lingui/core/macro';
import { FolderDown } from '@tamagui/lucide-icons';
import { oneOff, scale, Text } from '@tsynapse/ui';
import { useState, type DragEvent } from 'react';
import { View } from 'tamagui';

import type { DropZoneProps } from './drop-zone';
import { carriesFiles, readDrop } from './on-device/dropped-files';
import { chosenAs } from './on-device/sources.web';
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
  const [over, setOver] = useState(false);
  usePastedFiles(onFiles, always);

  const onDragOver = (event: DragEvent) => {
    if (!carriesFiles(event.dataTransfer)) return;
    event.preventDefault();
    setOver(true);
  };
  const onDragLeave = ({ currentTarget, relatedTarget }: DragEvent) => {
    if (!(relatedTarget instanceof Node) || !currentTarget.contains(relatedTarget)) setOver(false);
  };
  const take = async (dropped: DataTransfer) => {
    const { files, problem } = await readDrop(dropped);
    if (files.length > 0) onFiles(files.map(chosenAs));
    if (problem) onRefused(problem);
  };
  const onDrop = (event: DragEvent) => {
    if (!carriesFiles(event.dataTransfer)) return;
    event.preventDefault();
    setOver(false);
    void take(event.dataTransfer);
  };

  return (
    <div style={fitting} onDragOver={onDragOver} onDragLeave={onDragLeave} onDrop={onDrop}>
      {children}
      {over ? <DropHint /> : null}
    </div>
  );
}
