import type { LegendListRef, LegendListState } from '@legendapp/list/react-native';
import { useEffect, useImperativeHandle, useRef, type ReactElement, type Ref } from 'react';
import { FlatList, type FlatListProps } from 'react-native';

type LegendListProps<Item> = Omit<FlatListProps<Item>, 'renderItem' | 'data'> & {
  readonly ref?: Ref<Partial<LegendListRef>>;
  readonly data: readonly Item[];
  readonly renderItem: (info: { readonly item: Item }) => ReactElement;
  readonly onReady?: () => void;
};

const atTheEnd = { distanceFromEnd: 0, isFollowingEnd: true } as LegendListState;

export function LegendList<Item>({
  ref,
  data,
  renderItem,
  onReady,
  ...props
}: LegendListProps<Item>) {
  const list = useRef<FlatList<Item>>(null);
  const ready = useRef(onReady);
  useImperativeHandle(ref, () => ({
    getState: () => atTheEnd,
    getNativeScrollRef: () => list.current?.getNativeScrollRef(),
    scrollToEnd: () => {
      list.current?.scrollToEnd({ animated: false });
      return Promise.resolve();
    },
  }));
  useEffect(() => ready.current?.(), []);
  return (
    <FlatList
      {...props}
      ref={list}
      data={data}
      initialNumToRender={50}
      renderItem={({ item }) => renderItem({ item })}
    />
  );
}
