import { View } from 'tamagui';

import { isBlank } from '../../components/name-parts';
import { Name } from '../../components/name';

import { textOf, type Column } from './columns';
import { Text } from '../../components/text';

type CellProps<Row> = { readonly column: Column<Row>; readonly row: Row; readonly first: boolean };

const mostLines = 4;
const nothing = '–';

function Words<Row>({ column, row, first }: CellProps<Row>) {
  const text = textOf(column, row);
  if (first) {
    return (
      <View maxW="100%">
        <Name fontSize="$3" fontWeight="500" color="$color" lines={mostLines}>
          {text}
        </Name>
      </View>
    );
  }
  return (
    <Text
      maxW="100%"
      fontSize="$2"
      numberOfLines={mostLines}
      {...(isBlank(text) ? { color: '$textFaint', 'aria-hidden': true } : { color: '$color' })}
      {...(column.numeric ? { fontVariant: ['tabular-nums'] } : {})}
    >
      {isBlank(text) ? nothing : text}
    </Text>
  );
}

export function Cell<Row>({ column, row, first }: CellProps<Row>) {
  return (
    <View
      grow={1}
      width="100%"
      px="$3"
      py="$2"
      justify="center"
      items={column.numeric ? 'flex-end' : 'flex-start'}
    >
      {column.show ? column.show(row) : <Words column={column} row={row} first={first} />}
    </View>
  );
}
