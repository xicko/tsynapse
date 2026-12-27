import { oneOff } from '../theme/one-off';

export const insideRow = {
  items: 'center',
  gap: '$3',
  minH: oneOff(52, 'a row holds one line with some air'),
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
export const rowIcon = 20;
