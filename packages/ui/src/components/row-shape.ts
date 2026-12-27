import { PixelRatio } from 'react-native';

import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';

export const insideRow = {
  items: 'center',
  gap: '$3',
  minH: '$row',
  px: '$4',
  py: '$2.5',
} as const;

export const rowShape = {
  ...insideRow,
  width: '100%',
  borderWidth: 0,
  borderTopWidth: '$line.hairline',
  borderColor: '$borderColor',
  bg: '$surface',
} as const;

export const rowGap = '$0.5';
export const rowTitle = { fontSize: '$3', fontWeight: '500' } as const;
export const rowDetail = { fontSize: '$2' } as const;
export const rowIcon = scale.icon.large;

const leastText = oneOff(72, 'a short name fits in one line');

export const endGoesBelow = { flexWrap: 'wrap', alignContent: 'center', rowGap: '$1' } as const;

export function textBeforeAnEnd() {
  const flexBasis = leastText * Math.max(PixelRatio.getFontScale(), 1);
  return { grow: 1, shrink: 0, flexBasis, minW: 0, maxW: '100%' } as const;
}
