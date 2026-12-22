import { FolderDown } from '@tamagui/lucide-icons';
import { useEffect, useState, type DragEvent } from 'react';
import { Text, View } from 'tamagui';

import type { DropZoneProps } from './drop-zone';
import { carriesFiles, readDrop } from './on-device/dropped-files';
import { chosenFrom } from './on-device/sources.web';

const filling = {
  position: 'relative',
  display: 'flex',
  flexDirection: 'column',
  flex: 1,
  minHeight: 0,
} as const;

const fitting = { position: 'relative' } as const;

function keepPageOpen(event: globalThis.DragEvent) {
  if (carriesFiles(event.dataTransfer)) event.preventDefault();
}

function useDropsStayInApp() {
  useEffect(() => {
    window.addEventListener('dragover', keepPageOpen);
    window.addEventListener('drop', keepPageOpen);
    return () => {
      window.removeEventListener('dragover', keepPageOpen);
      window.removeEventListener('drop', keepPageOpen);
    };
  }, []);
}

function DropHint() {
  return (
    <View
      position="absolute"
      t={0}
      b={0}
      l={0}
      r={0}
      z={10}
      pointerEvents="none"
      items="center"
      justify="center"
      gap="$3"
      bg="$background"
      opacity={0.9}
    >
      <FolderDown size={64} strokeWidth={1} />
      <Text>Drop to upload</Text>
    </View>
  );
}

export function DropZone({ onFiles, onRefused, fill = false, children }: DropZoneProps) {
  const [over, setOver] = useState(false);
  useDropsStayInApp();

  const onDragOver = (event: DragEvent) => {
    if (!carriesFiles(event.dataTransfer)) return;
    event.preventDefault();
    setOver(true);
  };
  const onDragLeave = ({ currentTarget, relatedTarget }: DragEvent) => {
    if (!(relatedTarget instanceof Node) || !currentTarget.contains(relatedTarget)) setOver(false);
  };
  const onDrop = (event: DragEvent) => {
    if (!carriesFiles(event.dataTransfer)) return;
    event.preventDefault();
    setOver(false);
    const { files, folders } = readDrop(event.dataTransfer);
    if (folders > 0) onRefused('A folder cannot be uploaded. Drop the files in it instead.');
    if (files.length > 0) onFiles(files.map(chosenFrom));
  };

  return (
    <div
      style={fill ? filling : fitting}
      onDragOver={onDragOver}
      onDragLeave={onDragLeave}
      onDrop={onDrop}
    >
      {children}
      {over ? <DropHint /> : null}
    </div>
  );
}
