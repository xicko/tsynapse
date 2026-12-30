import { useState, type ReactNode } from 'react';
import { ScrollView } from 'react-native';
import { YStack } from 'tamagui';

export const givesWay = { early: 1_000, late: 1, never: 0 } as const;

type GivingWayProps = {
  readonly when?: keyof typeof givesWay;
  readonly tallest?: number;
  readonly least?: number;
  readonly bg?: '$surface';
  readonly children: ReactNode;
};

export function GivingWay({
  when = 'early',
  tallest = Infinity,
  least = 0,
  bg,
  children,
}: GivingWayProps) {
  const [content, setContent] = useState(0);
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
        onContentSizeChange={(_, whole) => setContent(whole)}
      >
        {children}
      </ScrollView>
    </YStack>
  );
}
