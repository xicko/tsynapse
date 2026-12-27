import { useWindowDimensions } from 'react-native';

import { scale } from '../theme/scale';
import { useShowsDialogs } from './dialog-window';

const shareOfWindow = 0.4;
const aroundTheText = 2 * (scale.space[3] + scale.line.hairline);

export function useHeightOfLines(lines = Infinity): number {
  const { height, fontScale } = useWindowDimensions();
  const isWide = useShowsDialogs();
  if (lines === Infinity) return Infinity;
  const share = Math.round(height * shareOfWindow);
  const line = scale.lineHeight.true * Math.max(fontScale, 1);
  return isWide ? share : Math.min(Math.round(lines * line) + aroundTheText, share);
}
