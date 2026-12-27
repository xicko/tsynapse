import { t } from '@lingui/core/macro';
import { Columns2 } from '@tamagui/lucide-icons';
import { useEffect, useRef, useState, type DragEvent } from 'react';

import { DropHint } from '@/components/drop-hint.web';
import { isUuid } from '@/components/is-uuid';
import { isCovered } from '@/keyboard/free-keys';

import { openSession } from '../open-agent';

import type { DropSessionProps, DropZone } from './drop-session';
import { draggedType } from './drag-session.web';
import { openAt } from './shown-sides';

const silence = 700;
const area = {
  position: 'relative',
  display: 'flex',
  flexDirection: 'column',
  flex: 1,
  minWidth: 0,
  minHeight: 0,
} as const;

function zoneAt({ clientX, currentTarget }: DragEvent, zones: readonly DropZone[]) {
  const { left, width } = currentTarget.getBoundingClientRect();
  const at = ((clientX - left) / width) * 100;
  return zones.findLast((zone) => at >= zone.left) ?? zones[0];
}

const isOurs = ({ dataTransfer }: DragEvent) =>
  dataTransfer.types.includes(draggedType) && !isCovered();

export function DropSession({ zones, children }: DropSessionProps) {
  const [over, setOver] = useState<DropZone>();
  const end = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(end.current), []);

  const leave = () => {
    clearTimeout(end.current);
    setOver(undefined);
  };
  const onDrag = (event: DragEvent) => {
    if (!isOurs(event)) return;
    event.preventDefault();
    const zone = zoneAt(event, zones);
    if (zone?.left !== over?.left || zone?.width !== over?.width) setOver(zone);
    clearTimeout(end.current);
    end.current = setTimeout(leave, silence);
  };
  const onDragLeave = ({ currentTarget, relatedTarget }: DragEvent) => {
    if (relatedTarget instanceof Node && !currentTarget.contains(relatedTarget)) leave();
  };
  const onDrop = (event: DragEvent) => {
    leave();
    if (!isOurs(event)) return;
    event.preventDefault();
    const sessionId = event.dataTransfer.getData(draggedType);
    const place = zoneAt(event, zones)?.place;
    if (!isUuid(sessionId)) return;
    if (place) openAt(sessionId, place);
    else openSession(sessionId);
  };

  return (
    <div
      style={area}
      onDragEnter={onDrag}
      onDragOver={onDrag}
      onDragLeave={onDragLeave}
      onDrop={onDrop}
    >
      {children}
      {over ? (
        <div
          style={{
            position: 'absolute',
            top: 0,
            bottom: 0,
            left: `${over.left}%`,
            width: `${over.width}%`,
          }}
        >
          <DropHint icon={Columns2}>{t`Open here`}</DropHint>
        </div>
      ) : null}
    </div>
  );
}
