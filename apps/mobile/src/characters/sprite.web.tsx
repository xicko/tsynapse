import { useInView } from '@tsynapse/ui';
import { Asset } from 'expo-asset';
import { useEffect, useRef } from 'react';

import { play } from './sprite-clock';
import { columns, type SpriteProps } from './sprite-sheet';

function positionOf(cell: number, rows: number): string {
  const across = ((cell % columns) * 100) / (columns - 1);
  const down = (Math.floor(cell / columns) * 100) / (rows - 1);
  return `${across}% ${down}%`;
}

export function Sprite({ source, rows, cells, size, phase, moves, smooth }: SpriteProps) {
  const part = useRef<HTMLDivElement>(null);
  const isSeen = useInView(part, moves);
  const still = positionOf(cells[0] ?? 0, rows);

  useEffect(() => {
    const element = part.current;
    if (!element || !moves || !isSeen) return undefined;
    const show = (position: string) => {
      if (element.style.backgroundPosition !== position) {
        element.style.backgroundPosition = position;
      }
    };
    const stop = play({ cells, phase, show: (cell) => show(positionOf(cell, rows)) });
    return () => {
      stop();
      show(still);
    };
  }, [cells, rows, phase, moves, isSeen, still]);

  return (
    <div
      ref={part}
      style={{
        width: size,
        height: size,
        backgroundImage: `url("${Asset.fromModule(source).uri}")`,
        backgroundSize: `${columns * 100}% ${rows * 100}%`,
        backgroundPosition: still,
        imageRendering: smooth ? 'auto' : 'pixelated',
      }}
    />
  );
}
