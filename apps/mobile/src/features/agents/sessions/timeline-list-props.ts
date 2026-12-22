import type { ReactElement, Ref } from 'react';

import { readingWidth } from '../bottom-bar';

import type { ListHandle, ScrollPlace } from './use-follow-end';

export const gap = 12;

export const listContent = {
  gap,
  padding: 16,
  width: '100%',
  maxWidth: readingWidth + 32,
  alignSelf: 'center',
} as const;

export type TimelineListProps<Row> = {
  readonly ref: Ref<ListHandle>;
  readonly rows: readonly Row[];
  readonly keyOf: (row: Row) => string;
  readonly renderRow: (row: Row) => ReactElement;
  readonly header: ReactElement;
  readonly onMoved: (place: ScrollPlace) => void;
  readonly onResized: () => void;
};
