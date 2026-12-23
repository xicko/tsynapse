import { Reveal, RowClosed } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { View } from 'react-native';

import type { MovingRow } from './moving-rows';

function Leaving({ children }: { readonly children: ReactNode }) {
  const [open, setOpen] = useState(true);
  return (
    <View aria-hidden pointerEvents="none">
      <Reveal open={open}>
        <View onLayout={() => requestAnimationFrame(() => setOpen(false))}>{children}</View>
      </Reveal>
    </View>
  );
}

type MovingRowViewProps = {
  readonly moves: MovingRow<unknown>['moves'];
  readonly onClosed: () => void;
  readonly children: ReactNode;
};

export function MovingRowView({ moves, onClosed, children }: MovingRowViewProps) {
  if (moves === 'out') return <Leaving>{children}</Leaving>;
  return (
    <RowClosed value={onClosed}>
      {moves ? (
        <Reveal open appears={moves === 'in'}>
          {children}
        </Reveal>
      ) : (
        children
      )}
    </RowClosed>
  );
}
