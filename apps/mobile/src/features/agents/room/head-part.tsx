import { Reveal, scale } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';

import { GivingWay } from '@/components/giving-way';

const tallest = scale.width.short;

type HeadPartProps = {
  readonly isThere: boolean;
  readonly bar: (open: boolean, onToggle: () => void) => ReactNode;
  readonly whole: ReactNode;
};

export function HeadPart({ isThere, bar, whole }: HeadPartProps) {
  const [open, setOpen] = useState(false);
  if (open && !isThere) setOpen(false);
  return (
    <>
      <Reveal open={isThere}>{isThere ? bar(open, () => setOpen(!open)) : null}</Reveal>
      <GivingWay when="late" tallest={tallest}>
        <Reveal open={isThere && open} follows>
          {isThere ? whole : null}
        </Reveal>
      </GivingWay>
    </>
  );
}
