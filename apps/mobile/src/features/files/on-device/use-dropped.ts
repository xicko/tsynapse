import { useState, type DragEvent } from 'react';

import { carriesFiles, readDrop } from './dropped-files';

type Dropped = Awaited<ReturnType<typeof readDrop>>;

type DropArea = {
  readonly mayTake?: () => boolean;
  readonly onDropped: (dropped: Dropped) => void;
};

const always = () => true;

export function useDropped({ mayTake = always, onDropped }: DropArea) {
  const [isOver, setOver] = useState(false);
  const isOurs = ({ dataTransfer }: DragEvent) => carriesFiles(dataTransfer) && mayTake();
  return {
    isOver,
    area: {
      onDragOver: (event: DragEvent) => {
        if (!isOurs(event)) return;
        event.preventDefault();
        setOver(true);
      },
      onDragLeave: ({ currentTarget, relatedTarget }: DragEvent) => {
        const isInside = relatedTarget instanceof Node && currentTarget.contains(relatedTarget);
        if (!isInside) setOver(false);
      },
      onDrop: (event: DragEvent) => {
        setOver(false);
        if (!isOurs(event)) return;
        event.preventDefault();
        void readDrop(event.dataTransfer).then(onDropped);
      },
    },
  };
}
