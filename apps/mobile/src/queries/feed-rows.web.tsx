import { useImperativeHandle, useLayoutEffect, useRef } from 'react';

import { columnStyle, spaceBelow } from '@/components/page-column';
import { VirtualList, type VirtualListHandle } from '@/virtual-list/virtual-list.web';

import { besideField, type FeedRowsProps } from './feed-rows-props';
import type { MovingRow } from './moving-rows';

const usualHeight = 72;
const endZone = 16;

const keyOf = ({ key }: MovingRow<unknown>) => key;

export function FeedRows<Row>({
  list,
  rows,
  renderRow,
  headings,
  upwards,
  gap,
  column,
  empty,
  footer,
  followScroll,
  onEndReached,
}: FeedRowsProps<Row>) {
  const shown = useRef<VirtualListHandle>(null);
  const atNewest = useRef(true);
  const place = useRef({ offset: 0, height: 0 });
  const scrollToNewest = () =>
    upwards ? shown.current?.scrollToEnd() : shown.current?.scrollToStart();
  const stayAtNewest = () => {
    if (upwards && atNewest.current) shown.current?.scrollToEnd();
  };

  useImperativeHandle(list, () => ({
    scrollToOffset: () => {
      atNewest.current = true;
      scrollToNewest();
    },
  }));

  useLayoutEffect(() => {
    if (upwards && atNewest.current) shown.current?.scrollToEnd();
  }, [rows, upwards]);

  return (
    <VirtualList
      ref={shown}
      testID="feed-list"
      rows={upwards ? [...rows].reverse() : rows}
      keyOf={keyOf}
      renderRow={renderRow}
      usualHeight={usualHeight}
      opensAt={upwards ? 'end' : 'start'}
      gap={gap}
      headings={headings}
      header={upwards ? footer : undefined}
      footer={
        <>
          {rows.length === 0 ? empty : null}
          {upwards ? null : footer}
        </>
      }
      onNearLastRow={onEndReached}
      contentContainerStyle={{
        ...(column ? columnStyle(column) : {}),
        flexGrow: 1,
        justifyContent: upwards && rows.length > 0 ? 'flex-end' : undefined,
        paddingBottom: upwards ? besideField : spaceBelow,
      }}
      onScroll={({ nativeEvent: { contentOffset, contentSize, layoutMeasurement } }) => {
        const offset = upwards
          ? contentSize.height - layoutMeasurement.height - contentOffset.y
          : contentOffset.y;
        const { height } = layoutMeasurement;
        const readerMovedUp =
          contentOffset.y < place.current.offset - 1 && height === place.current.height;
        place.current = { offset: contentOffset.y, height };
        if (offset <= endZone) atNewest.current = true;
        else if (readerMovedUp) atNewest.current = false;
        followScroll(offset);
      }}
      onContentSizeChange={stayAtNewest}
      onLayout={stayAtNewest}
    />
  );
}
