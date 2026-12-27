import { use } from 'react';
import { FlatList, type FlatListProps } from 'react-native';
import { getTokenValue } from 'tamagui';

import { ListInside } from './list-inside';

export function SheetList<Item>({ style, contentContainerStyle, ...props }: FlatListProps<Item>) {
  const edge = Number(getTokenValue('$4', 'space'));
  const end = Number(getTokenValue('$2', 'space'));
  const toTheEdges = { marginHorizontal: -edge, marginTop: -edge, marginBottom: -end };
  const inside = { paddingHorizontal: edge, paddingTop: edge, paddingBottom: end };
  return (
    <FlatList
      ref={use(ListInside)}
      style={[toTheEdges, style]}
      contentContainerStyle={[inside, contentContainerStyle]}
      {...props}
    />
  );
}
