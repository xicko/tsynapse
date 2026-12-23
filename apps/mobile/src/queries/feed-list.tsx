import { ArrowDown, ArrowUp } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { View } from 'tamagui';

import type { FeedItem } from './feed-pages';
import { ListFooter } from './query-list';
import { QueryView } from './query-view';
import type { FeedView } from './use-feed';
import { useManualRefresh } from './use-manual-refresh';

const spareEnd = 160;
export const readingWidth = 900;

export type RowPlace = { readonly first: boolean; readonly last: boolean };

type FeedListProps<Item> = {
  readonly feed: FeedView<Item>;
  readonly loading: string;
  readonly failed: string;
  readonly empty: { readonly title: string; readonly message: string };
  readonly countNew: (waiting: number, late: number) => string;
  readonly renderItem: (item: Item, place: RowPlace) => ReactElement;
  readonly newestAt?: 'top' | 'bottom';
  readonly gap: number;
};

export function FeedList<Item extends FeedItem>({
  feed,
  loading,
  failed,
  empty,
  countNew,
  renderItem,
  newestAt = 'top',
  gap,
}: FeedListProps<Item>) {
  const { items, waiting, late, error, refetch, loadOlder, loadingOlder, olderFailed } = feed;
  const { refreshing, refresh } = useManualRefresh(refetch);
  const upwards = newestAt === 'bottom';

  return (
    <View flex={1}>
      <QueryView query={{ data: items, error, refetch }} loading={loading} failed={failed}>
        {(shown) => (
          <FlatList
            ref={feed.list}
            testID="feed-list"
            data={shown}
            inverted={upwards && shown.length > 0}
            keyExtractor={({ id }) => id}
            renderItem={({ item, index }) =>
              renderItem(item, { first: index === 0, last: index === shown.length - 1 })
            }
            style={{ flex: 1 }}
            contentContainerStyle={{
              flexGrow: 1,
              gap,
              width: '100%',
              maxWidth: readingWidth,
              alignSelf: 'center',
              paddingBottom: upwards ? 0 : spareEnd,
            }}
            keyboardShouldPersistTaps="handled"
            initialNumToRender={12}
            windowSize={11}
            scrollEventThrottle={16}
            onScroll={({ nativeEvent }) => feed.followScroll(nativeEvent.contentOffset.y)}
            onEndReached={olderFailed ? undefined : loadOlder}
            refreshControl={
              upwards ? undefined : <RefreshControl refreshing={refreshing} onRefresh={refresh} />
            }
            ListEmptyComponent={<EmptyState title={empty.title} message={empty.message} />}
            ListFooterComponent={
              <ListFooter loading={loadingOlder} failed={olderFailed} onRetry={loadOlder} />
            }
          />
        )}
      </QueryView>
      <View
        role="status"
        position="absolute"
        l={0}
        r={0}
        {...(upwards ? { b: 12 } : { t: 12 })}
        items="center"
        pointerEvents="box-none"
      >
        {waiting > 0 ? (
          <Button
            look="primary"
            rounded={22}
            icon={upwards ? ArrowDown : ArrowUp}
            onPress={feed.showNewest}
          >
            {countNew(waiting, late)}
          </Button>
        ) : null}
      </View>
    </View>
  );
}
