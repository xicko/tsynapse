import { use } from 'react';
import { FlatList, type FlatListProps } from 'react-native';

import { ListInside } from './list-inside';

export function SheetList<Item>(props: FlatListProps<Item>) {
  return <FlatList ref={use(ListInside)} {...props} />;
}
