import type { ReactElement, Ref } from 'react';

import { columnStyle, pageEdge } from '@/components/page-column';

import type { ListHandle, ScrollPlace } from './use-follow-end';

export const gap = 12;

export const listContent = { ...columnStyle('text'), gap, paddingVertical: pageEdge } as const;

export type TimelineListProps<Row> = {
  readonly ref: Ref<ListHandle>;
  readonly rows: readonly Row[];
  readonly keyOf: (row: Row) => string;
  readonly renderRow: (row: Row) => ReactElement;
  readonly header: ReactElement;
  readonly onMoved: (place: ScrollPlace) => void;
  readonly onResized: () => void;
};
