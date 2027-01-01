import { scale, shadow, SmoothHeight } from '@tsynapse/ui';
import { useEffect, useState, type ReactNode } from 'react';
import { StyleSheet } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack, YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';
import { ScrollAboveKeyboard } from '@/keyboard/keyboard-room';
import { useContentSize } from '@/navigation/layout-store';

import { keepFieldInSight } from './keep-field-in-sight';
import type { MapRoom } from './map/map-types';

const cardWidth = scale.width.narrow;
const untilStill = 80;

const noRoom: MapRoom = { top: 0, right: 0, bottom: 0, left: 0 };

type Heights = { readonly top: number; readonly bottom: number };

export function useRoom() {
  const isWide = useContentSize().width >= scale.width.wide + cardWidth / 2;
  const [heights, setHeights] = useState<Heights>({ top: 0, bottom: 0 });
  const [room, setRoom] = useState(noRoom);

  useEffect(() => {
    const timer = setTimeout(
      () => setRoom(isWide ? { ...noRoom, left: cardWidth } : { ...noRoom, ...heights }),
      untilStill,
    );
    return () => clearTimeout(timer);
  }, [isWide, heights]);

  const measure = (part: Partial<Heights>) => setHeights((before) => ({ ...before, ...part }));
  return { isWide, room, measure };
}

type OverMapProps = {
  readonly isWide: boolean;
  readonly search: ReactNode;
  readonly credits: ReactNode;
  readonly action: ReactNode;
  readonly panel: ReactNode;
  readonly onHeight: (part: Partial<Heights>) => void;
};

function Panel({ isWide, children }: { readonly isWide: boolean; readonly children: ReactNode }) {
  const { bottom } = useSafeAreaInsets();
  const corners = isWide
    ? { rounded: '$5' as const }
    : { borderTopLeftRadius: '$5' as const, borderTopRightRadius: '$5' as const };
  return (
    <View {...corners} shrink={1} minH={0} overflow="hidden" bg="$raised" boxShadow={shadow.raised}>
      <ScrollAboveKeyboard
        style={styles.scroller}
        bottomOffset={pageEdge}
        alwaysBounceVertical={false}
        keyboardShouldPersistTaps="handled"
        onLayout={keepFieldInSight}
      >
        <SmoothHeight>
          <View p="$4" pb={isWide ? '$4' : pageEdge + bottom}>
            {children}
          </View>
        </SmoothHeight>
      </ScrollAboveKeyboard>
    </View>
  );
}

export function OverMap({ isWide, search, credits, action, panel, onHeight }: OverMapProps) {
  if (isWide) {
    return (
      <>
        <YStack position="absolute" t={0} l={0} maxH="100%" width={cardWidth} p="$4" gap="$3">
          {search}
          <Panel isWide>{panel}</Panel>
        </YStack>
        <XStack position="absolute" b="$2" r="$2" items="flex-end" gap="$2">
          {credits}
        </XStack>
        <View position="absolute" t="$4" r="$4">
          {action}
        </View>
      </>
    );
  }
  return (
    <YStack position="absolute" inset={0} justify="space-between" pointerEvents="box-none">
      <View
        p="$3"
        pointerEvents="box-none"
        onLayout={({ nativeEvent }) => onHeight({ top: nativeEvent.layout.height })}
      >
        {search}
      </View>
      <View
        shrink={1}
        minH={0}
        pointerEvents="box-none"
        onLayout={({ nativeEvent }) => onHeight({ bottom: nativeEvent.layout.height })}
      >
        <XStack p="$2" gap="$2" items="flex-end" justify="space-between" pointerEvents="box-none">
          {credits}
          {action}
        </XStack>
        <Panel isWide={false}>{panel}</Panel>
      </View>
    </YStack>
  );
}

const styles = StyleSheet.create({ scroller: { flexGrow: 0 } });
