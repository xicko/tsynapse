import type { Ref } from 'react';
import { FlatList, RefreshControl } from 'react-native';

import { columnStyle, spaceBelow } from '@/components/page-column';

import { besideField, type FeedRowsProps } from './feed-rows-props';
import type { MovingRow } from './moving-rows';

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
  refreshing,
  refresh,
}: FeedRowsProps<Row>) {
  return (
    <FlatList<MovingRow<Row>>
      ref={list as Ref<FlatList<MovingRow<Row>>>}
      testID="feed-list"
      data={rows}
      inverted={upwards && rows.length > 0}
      keyExtractor={({ key }) => key}
      renderItem={({ item }) => renderRow(item)}
      stickyHeaderIndices={[...headings]}
      removeClippedSubviews={false}
      style={{ flex: 1 }}
      contentContainerStyle={{
        ...(column ? columnStyle(column) : {}),
        flexGrow: 1,
        gap,
        paddingTop: upwards ? besideField : 0,
        paddingBottom: upwards ? 0 : spaceBelow,
      }}
      keyboardShouldPersistTaps="handled"
      initialNumToRender={12}
      windowSize={11}
      scrollEventThrottle={16}
      onScroll={({ nativeEvent }) => followScroll(nativeEvent.contentOffset.y)}
      onEndReached={onEndReached}
      refreshControl={
        upwards ? undefined : <RefreshControl refreshing={refreshing} onRefresh={refresh} />
      }
      ListEmptyComponent={empty}
      ListFooterComponent={footer}
    />
  );
}
