import { createContext } from 'react';
import type { FlatList } from 'react-native';

type List = Pick<FlatList, 'getScrollableNode'>;

export const ListInside = createContext<((list: List | null) => void) | undefined>(undefined);
