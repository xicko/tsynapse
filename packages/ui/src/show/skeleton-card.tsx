import type { ReactNode } from 'react';
import { styled, XStack, type FontSizeTokens } from 'tamagui';

import { Card } from '../components/card';

import { Skeleton, SkeletonText } from './skeleton';

export const SkeletonButton = styled(Skeleton, {
  width: '$10',
  height: '$true',
  rounded: '$4',
});

type SkeletonCardProps = {
  readonly lines: readonly FontSizeTokens[];
  readonly buttons?: number;
  readonly children?: ReactNode;
};

export function SkeletonCard({ lines, buttons = 0, children }: SkeletonCardProps) {
  return (
    <Card>
      {lines.map((size, line) => (
        <SkeletonText key={line} size={size} at={line} />
      ))}
      {children}
      {buttons > 0 ? (
        <XStack gap="$2">
          {Array.from({ length: buttons }, (_, button) => (
            <SkeletonButton key={button} />
          ))}
        </XStack>
      ) : null}
    </Card>
  );
}
