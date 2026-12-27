import type { ReactNode } from 'react';
import { XStack, type FontSizeTokens } from 'tamagui';

import { Card } from '../components/card';

import { Skeleton, SkeletonText } from './skeleton';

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
            <Skeleton key={button} width="$10" height="$8" rounded="$4" />
          ))}
        </XStack>
      ) : null}
    </Card>
  );
}
