import { styled, XStack } from 'tamagui';

import type { Columns } from './columns';

export const RowFrame = styled(XStack, {
  minH: '$8',
  borderTopWidth: '$line.hairline',
  borderColor: '$borderColor',
  bg: '$surface',
  variants: {
    pressable: {
      true: {
        cursor: 'pointer',
        hoverStyle: { bg: '$surfaceHover' },
        pressStyle: { bg: '$surfacePress' },
      },
    },
  } as const,
});

export type RowProps<Row> = {
  readonly columns: Columns<Row>;
  readonly row: Row;
  readonly place: number;
  readonly onPress: ((row: Row) => void) | undefined;
};
