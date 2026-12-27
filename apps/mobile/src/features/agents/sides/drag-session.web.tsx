import type { DragEvent } from 'react';

import { usesTouch } from '@/features/terminals/uses-touch';
import { useHasDetails } from '@/navigation/layout-store';

import type { DragSessionProps } from './drag-session';

export const draggedType = 'application/x-tsynapse-session';

const asBefore = { display: 'flex', flexDirection: 'column', minWidth: 0 } as const;

export function DragSession({ sessionId, children }: DragSessionProps) {
  const hasDetails = useHasDetails();
  if (sessionId === undefined) return children;
  const start = ({ dataTransfer }: DragEvent) => {
    dataTransfer.setData(draggedType, sessionId);
    dataTransfer.effectAllowed = 'move';
  };
  return (
    <div style={asBefore} draggable={hasDetails && !usesTouch()} onDragStart={start}>
      {children}
    </div>
  );
}
