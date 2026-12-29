import { Reveal, scale } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { View } from 'tamagui';

import { GivingWay } from '@/components/giving-way';

import type { Hold, Part } from './folding-head';
import { useFoldingPart, useHoldsHead } from './room-to-read';

const tallest = scale.width.short;

type HeadPartProps = {
  readonly name: Part & Hold;
  readonly isThere: boolean;
  readonly bar: (open: boolean, onToggle: () => void) => ReactNode;
  readonly whole: ReactNode;
};

export function HeadPart({ name, isThere, bar, whole }: HeadPartProps) {
  const [open, setOpen] = useState(false);
  if (open && !isThere) setOpen(false);
  const { isShown, onLayout } = useFoldingPart(name, isThere);
  useHoldsHead(name, open);
  return (
    <>
      <Reveal open={isShown}>
        {isThere ? <View onLayout={onLayout}>{bar(open, () => setOpen(!open))}</View> : null}
      </Reveal>
      <GivingWay when="late" tallest={tallest}>
        <Reveal open={isShown && open} follows>
          {isThere ? whole : null}
        </Reveal>
      </GivingWay>
    </>
  );
}
