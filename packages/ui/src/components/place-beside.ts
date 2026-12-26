export type Box = {
  readonly left: number;
  readonly top: number;
  readonly width: number;
  readonly height: number;
};

type Placing = {
  readonly beside: Box;
  readonly size: Pick<Box, 'width' | 'height'>;
  readonly within: Box;
  readonly gap: number;
};

const between = (least: number, wanted: number, most: number) =>
  Math.max(least, Math.min(wanted, most));

export function placeBeside({ beside, size, within, gap }: Placing) {
  const lowest = within.top + within.height - size.height;
  const below = beside.top + beside.height + gap;
  const above = beside.top - gap - size.height;
  const middle = beside.left + (beside.width - size.width) / 2;
  return {
    left: between(within.left, middle, within.left + within.width - size.width),
    top: between(within.top, below <= lowest ? below : above, lowest),
  };
}
