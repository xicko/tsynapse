import { scale } from '@tsynapse/ui';
import { useVirtualizer, type Virtualizer } from '@tanstack/react-virtual';
import {
  memo,
  useCallback,
  useEffect,
  useEffectEvent,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type ReactElement,
  type Ref,
} from 'react';
import { ScrollView, type ScrollViewInstance, type ScrollViewProps } from 'react-native';

import {
  measureNewRows,
  measureWhileShown,
  observeWhileShown,
  pushesWhatIsRead,
  scrollInScrollView,
} from './in-scroll-view';
import { endMark, rowMark } from './marks';
import { nearIndexes } from './near-indexes';

const rowStyle = {
  display: 'flex',
  flexDirection: 'column',
  flexShrink: 0,
} as const satisfies CSSProperties;
const headingStyle = {
  ...rowStyle,
  position: 'sticky',
  top: 0,
  zIndex: scale.zIndex.lifted,
} as const;
const anchoredHere = { flex: 1, overflowAnchor: 'none' } as object;
const noHeadings: readonly number[] = [];

export type RowPlace = { readonly key: string; readonly offset: number };

export type VirtualListHandle = {
  readonly seen: () => readonly RowPlace[];
  readonly putAt: (place: RowPlace) => void;
  readonly scrollToStart: () => void;
  readonly scrollToEnd: () => void;
  readonly element: () => HTMLElement | undefined;
};

type RowProps<Row> = {
  readonly row: Row;
  readonly renderRow: (row: Row) => ReactElement;
};

type VirtualListProps<Row> = Pick<
  ScrollViewProps,
  'testID' | 'contentContainerStyle' | 'onScroll' | 'onContentSizeChange' | 'onLayout'
> & {
  readonly ref: Ref<VirtualListHandle>;
  readonly rows: readonly Row[];
  readonly keyOf: (row: Row) => string;
  readonly renderRow: (row: Row) => ReactElement;
  readonly usualHeight: number;
  readonly opensAt: 'start' | 'end';
  readonly keeps?: 'start' | 'end';
  readonly gap?: number;
  readonly headings?: readonly number[];
  readonly header?: ReactElement;
  readonly footer?: ReactElement;
  readonly onNearLastRow?: (() => void) | undefined;
};

const MountedRow = memo(function MountedRow<Row>({ row, renderRow }: RowProps<Row>) {
  return renderRow(row);
}) as <Row>(props: RowProps<Row>) => ReactElement;

export function VirtualList<Row>({
  ref,
  rows,
  keyOf,
  renderRow,
  usualHeight,
  opensAt,
  keeps = opensAt,
  gap = 0,
  headings = noHeadings,
  header,
  footer,
  onNearLastRow,
  ...scrolling
}: VirtualListProps<Row>) {
  const list = useRef<ScrollViewInstance>(null);
  const top = useRef<HTMLDivElement>(null);
  const known = useRef<Virtualizer<HTMLElement, HTMLElement>>(null);
  const [above, setAbove] = useState(0);
  const element = () => {
    const node: unknown = list.current?.getScrollableNode();
    return node instanceof HTMLElement ? node : undefined;
  };

  const virtualizer = useVirtualizer<HTMLElement, HTMLElement>({
    count: rows.length,
    getScrollElement: () => element() ?? null,
    getItemKey: useCallback(
      (index: number) => {
        const row = rows[index];
        return row === undefined ? index : keyOf(row);
      },
      [rows, keyOf],
    ),
    estimateSize: () => usualHeight,
    observeElementRect: observeWhileShown,
    measureElement: measureWhileShown,
    scrollToFn: scrollInScrollView,
    rangeExtractor: (range) => nearIndexes(range, known.current?.measurementsCache ?? [], headings),
    gap,
    paddingStart: above,
    anchorTo: keeps,
    scrollEndThreshold: -1,
    ...(opensAt === 'end' ? { initialOffset: () => rows.length * usualHeight } : {}),
  });

  useLayoutEffect(() => {
    virtualizer.shouldAdjustScrollPositionOnItemSizeChange = pushesWhatIsRead;
    known.current = virtualizer;
  }, [virtualizer]);

  useLayoutEffect(() => queueMicrotask(() => measureNewRows(virtualizer)));

  useLayoutEffect(() => {
    if (top.current) setAbove(top.current.offsetTop + top.current.offsetHeight);
  }, [header]);

  useImperativeHandle(ref, () => ({
    element,
    seen: () => {
      const { scrollTop = 0, clientHeight = 0 } = element() ?? {};
      return virtualizer
        .getVirtualItems()
        .filter(({ start, end }) => end > scrollTop && start < scrollTop + clientHeight)
        .map(({ key, start }) => ({ key: String(key), offset: start - scrollTop }));
    },
    putAt: ({ key, offset }) => {
      const node = element();
      const row = virtualizer.measurementsCache.find((measured) => measured.key === key);
      if (node && row) node.scrollTop = row.start - offset;
    },
    scrollToStart: () => {
      const node = element();
      if (node) node.scrollTop = 0;
    },
    scrollToEnd: () => {
      const node = element();
      if (node) node.scrollTop = node.scrollHeight;
    },
  }));

  const mounted = virtualizer.getVirtualItems();
  const lastRow =
    opensAt === 'end' ? mounted[0]?.index === 0 : mounted.at(-1)?.index === rows.length - 1;
  const tellNearLastRow = useEffectEvent(() => onNearLastRow?.());
  const tells = lastRow && onNearLastRow !== undefined;
  useEffect(() => {
    if (tells) tellNearLastRow();
  }, [tells, rows.length]);

  return (
    <ScrollView {...scrolling} ref={list} style={anchoredHere} scrollEventThrottle={16}>
      <div ref={top}>{header}</div>
      <div
        {...(opensAt === 'end' ? { [endMark]: '' } : {})}
        style={{ paddingBottom: virtualizer.getTotalSize() - (mounted.at(-1)?.end ?? above) }}
      >
        {mounted.map(({ key, index, start }, place) => {
          const row = rows[index];
          return row === undefined ? null : (
            <div
              key={key}
              ref={virtualizer.measureElement}
              data-index={index}
              {...(headings.includes(index) ? {} : { [rowMark]: String(key) })}
              style={{
                ...(headings.includes(index) ? headingStyle : rowStyle),
                marginTop: start - (mounted[place - 1]?.end ?? above),
              }}
            >
              <MountedRow row={row} renderRow={renderRow} />
            </div>
          );
        })}
      </div>
      {footer}
    </ScrollView>
  );
}
