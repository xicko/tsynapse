import { scale } from '@tsynapse/ui';
import type { ReactElement, RefObject } from 'react';

import type { ColumnKind } from '@/components/page-column';

import type { MovingRow } from './moving-rows';

export const besideField = scale.space[3];

export type FeedScroller = {
  readonly scrollToOffset: (to: { readonly offset: number; readonly animated: boolean }) => void;
};

export type FeedRowsProps<Row> = {
  readonly list: RefObject<FeedScroller | null>;
  readonly rows: readonly MovingRow<Row>[];
  readonly renderRow: (row: MovingRow<Row>) => ReactElement;
  readonly headings: readonly number[];
  readonly upwards: boolean;
  readonly gap: number;
  readonly column: ColumnKind | undefined;
  readonly empty: ReactElement;
  readonly footer: ReactElement;
  readonly followScroll: (offset: number) => void;
  readonly onEndReached: (() => void) | undefined;
  readonly refreshing: boolean;
  readonly refresh: () => void;
};
