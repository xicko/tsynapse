import { use } from 'react';
import { FlatList, type FlatListProps } from 'react-native';
import { getTokenValue } from 'tamagui';

import { ListInside } from './list-inside';

type SheetListProps<Item> = FlatListProps<Item> & { readonly toTheEdges?: boolean };

export function SheetList<Item>({
  toTheEdges = true,
  style,
  contentContainerStyle,
  ...props
}: SheetListProps<Item>) {
  const edge = Number(getTokenValue('$4', 'space'));
  const end = Number(getTokenValue('$2', 'space'));
  const wide = { marginHorizontal: -edge, marginTop: -edge, marginBottom: -end };
  const inside = { paddingHorizontal: edge, paddingTop: edge, paddingBottom: end };
  return (
    <FlatList
      ref={use(ListInside)}
      style={[toTheEdges && wide, style]}
      contentContainerStyle={[toTheEdges && inside, contentContainerStyle]}
      {...props}
    />
  );
}
