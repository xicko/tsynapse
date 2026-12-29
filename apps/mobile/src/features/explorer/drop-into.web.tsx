import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { isCovered } from '@/keyboard/free-keys';

import { DropHint } from '../files/drop-hint.web';
import { chosenAs } from '../files/on-device/sources.web';
import { useDropped } from '../files/on-device/use-dropped';

import type { DropIntoProps } from './drop-into';

const whole = {
  position: 'relative',
  display: 'flex',
  flexDirection: 'column',
  flex: 1,
  minHeight: 0,
} as const;

export function DropInto({ onFiles, children }: DropIntoProps) {
  const { isOver, area } = useDropped({
    mayTake: () => onFiles !== undefined && !isCovered(),
    onDropped: ({ files, problem }) => {
      if (problem) {
        showToast({ title: t`Not everything can be sent`, message: problem, tone: 'error' });
      }
      if (files.length > 0) onFiles?.(files.map(chosenAs));
    },
  });
  return (
    <div style={whole} {...area}>
      {children}
      {isOver ? <DropHint /> : null}
    </div>
  );
}
