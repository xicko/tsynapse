import type { AgentOpenPullRequest } from '@tsynapse/api';
import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

import { PullLines } from './pull-lines';

const buttons = [0, 1, 2];

export function PullsShape() {
  return (
    <YStack gap="$3">
      <View px="$1">
        <SkeletonText size="$2" />
      </View>
      <SkeletonGroup icon />
    </YStack>
  );
}

export function PullShape({ row }: { readonly row: AgentOpenPullRequest | undefined }) {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      <YStack gap="$1">
        {row ? (
          <PullLines pull={row} />
        ) : (
          <>
            <SkeletonText size="$5" />
            <SkeletonText at={1} />
            <SkeletonText size="$2" lines={2} at={2} />
          </>
        )}
        <XStack mt="$2" gap="$2" flexWrap="wrap">
          {buttons.map((button) => (
            <SkeletonButton key={button} />
          ))}
        </XStack>
      </YStack>
      <SkeletonText lines={2} />
      <SkeletonGroup heading icon rows={3} />
      <SkeletonGroup heading icon rows={3} />
    </PageColumn>
  );
}
