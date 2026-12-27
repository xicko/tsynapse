import { useRef, useState } from 'react';
import { StyleSheet, type LayoutChangeEvent } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, type TamaguiElement } from 'tamagui';

import { boxOf } from '../components/measured';
import { placeBeside, type Box } from '../components/place-beside';
import { useHeldHint } from './held-hint';
import { edgeOfHints, gapOfHints, HintFrame, HintText } from './hint-look';

const fromTheLeft = { direction: 'ltr' } as const;

function HeldHint({ text, beside }: { readonly text: string; readonly beside: Box }) {
  const insets = useSafeAreaInsets();
  const around = useRef<TamaguiElement>(null);
  const [room, setRoom] = useState<Box>();
  const [size, setSize] = useState<Pick<Box, 'width' | 'height'>>();
  const place =
    room && size
      ? placeBeside({
          beside: { ...beside, left: beside.left - room.left, top: beside.top - room.top },
          size,
          within: {
            left: insets.left + edgeOfHints,
            top: insets.top + edgeOfHints,
            width: room.width - insets.left - insets.right - 2 * edgeOfHints,
            height: room.height - insets.top - insets.bottom - 2 * edgeOfHints,
          },
          gap: gapOfHints,
          first: 'above',
        })
      : undefined;
  return (
    <View
      ref={around}
      style={[StyleSheet.absoluteFill, fromTheLeft]}
      pointerEvents="none"
      onLayout={() => setRoom(boxOf(around.current))}
    >
      <HintFrame
        testID="hint"
        animation="quick"
        animateOnly={['opacity']}
        position="absolute"
        opacity={place ? 1 : 0}
        l={place?.left ?? 0}
        t={place?.top ?? 0}
        onLayout={({ nativeEvent }: LayoutChangeEvent) => setSize(nativeEvent.layout)}
      >
        <HintText>{text}</HintText>
      </HintFrame>
    </View>
  );
}

export function HintHost() {
  const hint = useHeldHint();
  return hint ? <HeldHint key={hint.text} {...hint} /> : null;
}

export const HintHostInside = HintHost;
