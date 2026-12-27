import type { ReactNode } from 'react';
import { View as Frame } from 'react-native';
import { styled, View, YStack, type FontSizeTokens } from 'tamagui';

import { FadeIn } from '../components/fade-in';
import { shortWait } from '../components/pressable';
import { Text } from '../components/text';

export const Skeleton = styled(View, {
  shrink: 0,
  maxW: '100%',
  height: '$4',
  rounded: '$2',
  bg: '$control',
});

const widths = ['62%', '46%', '71%', '54%'] as const;
const besideTheLine = '15%';
const emptyLine = '\u00a0';

type SkeletonTextProps = {
  readonly size?: FontSizeTokens;
  readonly lines?: number;
  readonly at?: number;
  readonly widest?: `${number}%`;
};

export function SkeletonText({
  size = '$3',
  lines = 1,
  at = 0,
  widest = '100%',
}: SkeletonTextProps) {
  return (
    <YStack width={widest}>
      {Array.from({ length: lines }, (_, line) => (
        <View key={line} width={widths[(at + line) % widths.length] ?? '100%'}>
          <Text fontSize={size}>{emptyLine}</Text>
          <Skeleton
            position="absolute"
            l={0}
            r={0}
            height="auto"
            t={besideTheLine}
            b={besideTheLine}
          />
        </View>
      ))}
    </YStack>
  );
}

type LoadingShapeProps = { readonly label: string; readonly children: ReactNode };

export function LoadingShape({ label, children }: LoadingShapeProps) {
  return (
    <Frame accessible role="status" aria-busy aria-label={label}>
      <FadeIn after={shortWait}>
        <View aria-hidden pointerEvents="none">
          {children}
        </View>
      </FadeIn>
    </Frame>
  );
}
