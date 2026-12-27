import { scale } from '@tsynapse/ui';

import { columnWidths, pageEdge } from '@/components/page-column';

export const besideGap = scale.space[2];

const usual = 32;
const largest = 40;
const least = 20;
const readablePart = 2 / 3;
const partOfThePage = 0.8;
const partOfTheFrame = 0.88;
const insideFrame = scale.space[3];

export type RoomBeside = {
  readonly edge: number;
  readonly face: number;
  readonly widest: number;
  readonly widestOwn: number;
};

export function roomBeside(pageWidth: number, fontScale: number, framed: boolean): RoomBeside {
  const column = Math.min(pageWidth, columnWidths.list);
  const edge = framed ? insideFrame : pageEdge;
  const around = framed ? pageEdge + scale.line.hairline : 0;
  const row = column - 2 * (around + edge);
  const left = row - besideGap - column * readablePart;
  const face = Math.floor(Math.max(least, Math.min(largest, usual * fontScale, left)));
  const beside = face + besideGap;
  const most = framed ? row * partOfTheFrame : column * partOfThePage;
  return {
    edge,
    face,
    widest: Math.floor(framed ? most - beside : Math.min(row - beside, most)),
    widestOwn: Math.floor(most),
  };
}
