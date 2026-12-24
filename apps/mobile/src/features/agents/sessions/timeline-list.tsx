import { useImperativeHandle, useRef } from 'react';
import { FlatList } from 'react-native';

import { openingSize } from './timeline';
import { listContent, type TimelineListProps } from './timeline-list-props';
import { placeOf } from './use-follow-end';

const keepWhatIsRead = { minIndexForVisible: 0 };

export function TimelineList<Row>({
  ref,
  rows,
  keyOf,
  renderRow,
  header,
  footer,
  onMoved,
  onHeld,
  onResized,
}: TimelineListProps<Row>) {
  const list = useRef<FlatList<Row>>(null);
  useImperativeHandle(ref, () => ({
    scrollToEnd: () => list.current?.getScrollResponder()?.scrollToEnd({ animated: false }),
  }));
  return (
    <FlatList
      ref={list}
      testID="timeline"
      data={rows}
      keyExtractor={keyOf}
      renderItem={({ item }) => renderRow(item)}
      ListHeaderComponent={header}
      ListFooterComponent={footer}
      contentContainerStyle={listContent}
      initialNumToRender={openingSize}
      windowSize={11}
      maintainVisibleContentPosition={keepWhatIsRead}
      removeClippedSubviews={false}
      keyboardShouldPersistTaps="handled"
      scrollEventThrottle={16}
      onScroll={(event) => onMoved(placeOf(event))}
      onScrollBeginDrag={() => onHeld(true)}
      onScrollEndDrag={() => onHeld(false)}
      onContentSizeChange={onResized}
      onLayout={onResized}
    />
  );
}
