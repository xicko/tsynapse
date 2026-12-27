import { scale } from '@tsynapse/ui';
import { Platform } from 'react-native';

import { columnWidths, pageEdge } from '@/components/page-column';

export const besideGap = scale.space[2];

const usual = 32;
const largest = 40;
const least = 20;
const partOfThePage = 2 / 3;
const usualPart = 0.88;
const buttons = Platform.OS === 'web' ? 2 * scale.size.true + scale.space[2] : 0;
const edges = 2 * (pageEdge + scale.line.hairline + scale.space[3]);

export type RoomBeside = { readonly face: number; readonly widest: number };

export function roomBeside(pageWidth: number, fontScale: number): RoomBeside {
  const column = Math.min(pageWidth, columnWidths.list);
  const row = column - edges;
  const readable = column * partOfThePage;
  const left = row - besideGap - readable;
  const face = Math.floor(Math.max(least, Math.min(largest, usual * fontScale, left)));
  const beside = face + besideGap;
  return {
    face,
    widest: Math.floor(
      Math.min(row - beside, Math.max(readable + buttons, row * usualPart - beside)),
    ),
  };
}
