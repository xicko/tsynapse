import { styled, View } from 'tamagui';

import { wordsFromTheStart } from '../../components/pressable';
import { focusRing } from '../../theme/focus-ring';

import { Cell } from './cell';
import { usePlaceOf } from './columns';
import { RowFrame, type RowProps } from './row-frame';

const PressableCell = styled(View, {
  tag: 'button',
  grow: 1,
  p: '$0',
  borderWidth: '$0',
  bg: 'transparent',
  cursor: 'pointer',
  focusVisibleStyle: focusRing,
});

export function TableRow<Row>({ columns, row, place, onPress }: RowProps<Row>) {
  const placeOf = usePlaceOf();
  return (
    <RowFrame
      role="row"
      {...{ 'aria-rowindex': place }}
      {...(onPress ? { pressable: true, onPress: () => onPress(row) } : {})}
    >
      {columns.map((column, index) => (
        <View key={column.key} role={index === 0 ? 'rowheader' : 'cell'} {...placeOf(column)}>
          {index === 0 && onPress ? (
            <PressableCell {...wordsFromTheStart}>
              <Cell column={column} row={row} first />
            </PressableCell>
          ) : (
            <Cell column={column} row={row} first={index === 0} />
          )}
        </View>
      ))}
    </RowFrame>
  );
}
