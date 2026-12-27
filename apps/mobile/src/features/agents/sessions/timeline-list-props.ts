import { scale } from '@tsynapse/ui';
import { useRef, type ReactElement, type Ref } from 'react';
import type { LayoutChangeEvent } from 'react-native';

import { columnStyle, pageEdge } from '@/components/page-column';

import type { ListHandle, ListSize, ScrollPlace } from './use-follow-end';

export const gap = scale.space[3];

export const listContent = { ...columnStyle('text'), paddingTop: pageEdge } as const;

export type TimelineListProps<Row> = {
  readonly ref: Ref<ListHandle>;
  readonly rows: readonly Row[];
  readonly opensAt: 'start' | 'end';
  readonly follows: boolean;
  readonly keyOf: (row: Row) => string;
  readonly renderRow: (row: Row) => ReactElement;
  readonly header: ReactElement;
  readonly footer: ReactElement;
  readonly onMoved: (place: ScrollPlace) => void;
  readonly onHeld: (isHeld: boolean) => void;
  readonly onResized: (size?: ListSize) => void;
};

export function useListSize(onResized: (size: ListSize) => void) {
  const size = useRef<ListSize>({ viewport: 0, content: 0 });
  const change = (part: Partial<ListSize>) => {
    size.current = { ...size.current, ...part };
    onResized(size.current);
  };
  return {
    onLayout: ({ nativeEvent }: LayoutChangeEvent) =>
      change({ viewport: nativeEvent.layout.height }),
    onContentSizeChange: (_: number, content: number) => change({ content }),
  };
}
