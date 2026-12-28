import { useRef, useState, type ReactNode } from 'react';
import { ScrollView } from 'react-native';
import { YStack } from 'tamagui';

export const givesWay = { early: 1_000, late: 1, never: 0 } as const;

type GivingWayProps = {
  readonly when?: keyof typeof givesWay;
  readonly tallest?: number;
  readonly least?: number;
  readonly bg?: '$surface';
  readonly onHidden?: ((height: number) => void) | undefined;
  readonly children: ReactNode;
};

export function GivingWay({
  when = 'early',
  tallest = Infinity,
  least = 0,
  bg,
  onHidden,
  children,
}: GivingWayProps) {
  const heights = useRef({ whole: 0, shown: 0 });
  const [content, setContent] = useState(0);
  const tell = (measured: Partial<typeof heights.current>) => {
    Object.assign(heights.current, measured);
    const { whole, shown } = heights.current;
    onHidden?.(Math.max(Math.min(whole, tallest) - shown, 0));
  };
  return (
    <YStack shrink={givesWay[when]} minH={Math.min(content, least)} {...(bg ? { bg } : {})}>
      <ScrollView
        style={{
          flexGrow: 0,
          flexShrink: 1,
          minHeight: 0,
          maxHeight: Number.isFinite(tallest) ? tallest : undefined,
        }}
        contentContainerStyle={{ overflow: 'hidden' }}
        keyboardShouldPersistTaps="handled"
        nestedScrollEnabled
        onLayout={({ nativeEvent }) => tell({ shown: nativeEvent.layout.height })}
        onContentSizeChange={(_, whole) => {
          setContent(whole);
          tell({ whole });
        }}
      >
        {children}
      </ScrollView>
    </YStack>
  );
}
