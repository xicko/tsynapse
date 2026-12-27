import { View } from 'tamagui';

import { readAsOne, reachable } from '../../components/pressable';

import { Cell } from './cell';
import { inWords, usePlaceOf } from './columns';
import { RowFrame, type RowProps } from './row-frame';

export function TableRow<Row>({ columns, row, onPress }: RowProps<Row>) {
  const placeOf = usePlaceOf();
  return (
    <RowFrame
      {...(onPress
        ? { ...reachable, role: 'button', pressable: true, onPress: () => onPress(row) }
        : readAsOne)}
      aria-label={inWords(columns, row)}
    >
      {columns.map((column, index) => (
        <View key={column.key} {...placeOf(column)}>
          <Cell column={column} row={row} first={index === 0} />
        </View>
      ))}
    </RowFrame>
  );
}
