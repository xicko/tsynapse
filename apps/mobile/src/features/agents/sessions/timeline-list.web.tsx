import { useEffect, useEffectEvent, useImperativeHandle, useLayoutEffect, useRef } from 'react';

import { VirtualList, type VirtualListHandle } from '@/virtual-list/virtual-list.web';

import { useListContent, useListSize, type TimelineListProps } from './timeline-list-props';
import { placeOf } from './use-follow-end';

const wheelRest = 150;
const usualHeight = 160;

export function TimelineList<Row>({
  ref,
  rows,
  opensAt,
  keyOf,
  renderRow,
  header,
  footer,
  onMoved,
  onHeld,
  onResized,
}: TimelineListProps<Row>) {
  const list = useRef<VirtualListHandle>(null);

  useImperativeHandle(ref, () => {
    const scrollToEnd = () => list.current?.scrollToEnd();
    return {
      scrollToEnd,
      stayAtEnd: scrollToEnd,
      seen: () => list.current?.seen() ?? [],
      putAt: (place) => list.current?.putAt(place),
    };
  });

  const hold = useEffectEvent(onHeld);

  useEffect(() => {
    const node = list.current?.element();
    if (!node) return undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const holdForWheel = ({ deltaY }: WheelEvent) => {
      if (deltaY >= 0) return;
      clearTimeout(timer);
      timer = setTimeout(() => hold(false), wheelRest);
      hold(true);
    };
    node.addEventListener('wheel', holdForWheel, { passive: true });
    return () => {
      clearTimeout(timer);
      node.removeEventListener('wheel', holdForWheel);
    };
  }, []);

  useLayoutEffect(() => onResized(), [rows, onResized]);

  return (
    <VirtualList
      ref={list}
      testID="timeline"
      rows={rows}
      keyOf={keyOf}
      renderRow={renderRow}
      usualHeight={usualHeight}
      opensAt={opensAt}
      keeps="end"
      header={header}
      footer={footer}
      contentContainerStyle={useListContent()}
      onScroll={(event) => onMoved(placeOf(event))}
      {...useListSize(onResized)}
    />
  );
}
