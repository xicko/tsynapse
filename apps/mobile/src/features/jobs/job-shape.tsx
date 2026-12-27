import { Card } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const buttons = [0, 1, 2];

export function JobShape() {
  return (
    <PageColumn kind="list" pt={pageEdge} gap="$4">
      <Card>
        <XStack items="center" gap="$3" minH="$true">
          <View flex={1}>
            <SkeletonText size="$5" />
          </View>
          <Skeleton width="$8" height="$5" rounded="$round" />
        </XStack>
        <SkeletonText lines={2} at={2} />
        <SkeletonText size="$2" at={1} />
        <XStack justify="flex-end" flexWrap="wrap" gap="$2" mt="$2">
          {buttons.map((button) => (
            <SkeletonButton key={button} />
          ))}
        </XStack>
      </Card>
      <SkeletonGroup heading />
    </PageColumn>
  );
}
