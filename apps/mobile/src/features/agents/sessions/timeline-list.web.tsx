import { useDeferredValue, useImperativeHandle, useLayoutEffect, useRef, useState } from 'react';
import { ScrollView, View, type HostInstance, type ScrollViewInstance } from 'react-native';

import { createNearRows, NearRow } from './near-row';
import { gap, listContent, type TimelineListProps } from './timeline-list-props';
import { placeOf } from './use-follow-end';

const anchored = { overflowAnchor: 'none' } as object;

function topOf(row: HTMLElement | null | undefined): number {
  return row?.offsetTop ?? 0;
}

export function TimelineList<Row>({
  ref,
  rows,
  keyOf,
  renderRow,
  header,
  onMoved,
  onResized,
}: TimelineListProps<Row>) {
  const list = useRef<ScrollViewInstance>(null);
  const firstRow = useRef({ key: '', top: 0 });
  const container = useRef<HostInstance>(null);
  const [width, setWidth] = useState(0);
  const settledWidth = useDeferredValue(width);

  const scroller = () => list.current?.getScrollableNode() as unknown as HTMLElement | undefined;

  const [nearRows] = useState(createNearRows);

  useImperativeHandle(ref, () => ({
    scrollToEnd: () => {
      const node = scroller();
      if (node) node.scrollTop = node.scrollHeight;
    },
  }));

  useLayoutEffect(() => {
    const node = scroller();
    if (node) nearRows.scrollIn(node);
  }, [nearRows]);

  useLayoutEffect(() => {
    const elements = (container.current as unknown as HTMLElement | null)?.children;
    const node = scroller();
    if (!elements || !node) return;
    const { key, top } = firstRow.current;
    const [first] = rows;
    const index = rows.findIndex((row) => keyOf(row) === key);
    if (index > 0) node.scrollTop += topOf(elements[index] as HTMLElement) - top;
    firstRow.current = {
      key: first === undefined ? '' : keyOf(first),
      top: topOf(elements[0] as HTMLElement),
    };
    onResized();
  }, [rows, keyOf, onResized]);

  return (
    <ScrollView
      ref={list}
      testID="timeline"
      style={anchored}
      contentContainerStyle={listContent}
      scrollEventThrottle={16}
      onScroll={(event) => onMoved(placeOf(event))}
      onContentSizeChange={onResized}
      onLayout={onResized}
    >
      {header}
      <View
        ref={container}
        style={{ gap }}
        onLayout={({ nativeEvent }) => setWidth(nativeEvent.layout.width)}
      >
        {rows.map((row) => (
          <NearRow key={keyOf(row)} rows={nearRows} width={settledWidth}>
            {renderRow(row)}
          </NearRow>
        ))}
      </View>
    </ScrollView>
  );
}
