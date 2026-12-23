import { showToast } from '@tsynapse/ui';
import { useEffect, useState } from 'react';

import { isCovered } from '@/keyboard/free-keys';

import { carriesFiles, readDrop } from '../on-device/dropped-files';
import { chosenAs } from '../on-device/sources.web';
import { usePastedFiles } from '../on-device/use-pasted-files';
import { openUploadSheet } from '../open-upload-sheet';
import { DropFrame, type Hovered } from './drop-frame.web';
import { targetMark } from './takes-drops';

const silence = 700;

function hoveredAt({ target }: DragEvent): Hovered {
  const element = target instanceof Element ? target.closest(`[${targetMark}]`) : null;
  const targetId = element?.getAttribute(targetMark);
  if (!element || !targetId) return {};
  const { left, top, width, height } = element.getBoundingClientRect();
  return { targetId, box: { left, top, width, height } };
}

const isSame = (one: Hovered | undefined, other: Hovered) =>
  one?.targetId === other.targetId &&
  one?.box?.top === other.box?.top &&
  one?.box?.left === other.box?.left;

async function take(dropped: DataTransfer, targetId: string | undefined) {
  const { files, problem } = await readDrop(dropped);
  if (problem) showToast({ title: 'Not everything can be sent', message: problem, tone: 'error' });
  if (files.length > 0) openUploadSheet(files.map(chosenAs), targetId);
}

export function DropAnywhere() {
  const [hovered, setHovered] = useState<Hovered>();
  usePastedFiles(openUploadSheet, () => !isCovered());

  useEffect(() => {
    let end: ReturnType<typeof setTimeout> | undefined;
    const leave = () => {
      clearTimeout(end);
      setHovered(undefined);
    };
    const isOurs = (event: DragEvent) => {
      if (!carriesFiles(event.dataTransfer) || event.defaultPrevented) return false;
      event.preventDefault();
      return !isCovered();
    };
    const onDragOver = (event: DragEvent) => {
      if (!isOurs(event)) {
        leave();
        return;
      }
      const next = hoveredAt(event);
      setHovered((before) => (before && isSame(before, next) ? before : next));
      clearTimeout(end);
      end = setTimeout(leave, silence);
    };
    const onDrop = (event: DragEvent) => {
      leave();
      if (!isOurs(event) || !event.dataTransfer) return;
      void take(event.dataTransfer, hoveredAt(event).targetId);
    };
    window.addEventListener('dragover', onDragOver);
    window.addEventListener('drop', onDrop);
    return () => {
      clearTimeout(end);
      window.removeEventListener('dragover', onDragOver);
      window.removeEventListener('drop', onDrop);
    };
  }, []);

  return hovered ? <DropFrame {...hovered} /> : null;
}
