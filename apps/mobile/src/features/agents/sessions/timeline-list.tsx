import { LegendList, type LegendListRef } from '@legendapp/list/react-native';
import { createSight, InSight } from '@tsynapse/ui';
import { useEffect, useImperativeHandle, useRef, useState, type ComponentRef } from 'react';
import { View } from 'react-native';

import { useListContent, useListSize, type TimelineListProps } from './timeline-list-props';
import { useLanding } from './use-landing';
import { placeOf } from './use-follow-end';

const keepWhatIsRead = { data: true, size: true } as const;
const stayAtTheEnd = {
  animated: false,
  on: { dataChange: true, footerLayout: true, itemLayout: true, layout: true },
} as const;
const onlyAtTheEnd = 0;
const usualHeight = 120;
const mountedAround = 500;
const filling = { flex: 1 } as const;
const hidden = { flex: 1, opacity: 0 } as const;

export function TimelineList<Row extends { readonly kind: string }>({
  ref,
  rows,
  opensAt,
  follows,
  keyOf,
  renderRow,
  header,
  footer,
  onMoved,
  onHeld,
  onResized,
}: TimelineListProps<Row>) {
  const list = useRef<LegendListRef>(null);
  const frame = useRef<ComponentRef<typeof View>>(null);
  const [sight] = useState(createSight);
  useEffect(() => sight.framedBy(() => frame.current), [sight]);
  useImperativeHandle(ref, () => ({
    scrollToEnd: () => void list.current?.scrollToEnd({ animated: false }),
    stayAtEnd: () => undefined,
    seen: () => {
      const { start = 0, end = -1, scroll = 0, positionAtIndex } = list.current?.getState() ?? {};
      return rows.slice(start, end + 1).map((row, index) => ({
        key: keyOf(row),
        offset: (positionAtIndex?.(start + index) ?? 0) - scroll,
      }));
    },
    putAt: ({ key, offset }) => {
      const position = list.current?.getState().positionByKey(key);
      if (position === undefined) return;
      void list.current?.scrollToOffset({ offset: position - offset, animated: false });
    },
  }));
  const { hasLanded, ready, look } = useLanding(() => {
    const { distanceFromEnd = 0, isFollowingEnd = false } = list.current?.getState() ?? {};
    return opensAt === 'start' || !isFollowingEnd || distanceFromEnd <= 2;
  });
  const size = useListSize(onResized);
  return (
    <InSight of={sight}>
      <View ref={frame} style={hasLanded ? filling : hidden}>
        <LegendList
          ref={list}
          testID="timeline"
          style={filling}
          data={rows}
          extraData={renderRow}
          keyExtractor={keyOf}
          getItemType={({ kind }) => kind}
          renderItem={({ item }) => renderRow(item)}
          ListHeaderComponent={header}
          ListFooterComponent={footer}
          contentContainerStyle={useListContent()}
          estimatedItemSize={usualHeight}
          drawDistance={mountedAround}
          initialScrollAtEnd={opensAt === 'end'}
          maintainScrollAtEnd={follows ? stayAtTheEnd : false}
          maintainScrollAtEndThreshold={onlyAtTheEnd}
          maintainVisibleContentPosition={keepWhatIsRead}
          keyboardShouldPersistTaps="handled"
          scrollEventThrottle={16}
          onReady={ready}
          onMetricsChange={look}
          onScroll={(event) => {
            sight.moved();
            look();
            if (hasLanded) onMoved(placeOf(event));
          }}
          onScrollBeginDrag={() => onHeld(true)}
          onScrollEndDrag={() => onHeld(false)}
          {...size}
        />
      </View>
    </InSight>
  );
}
