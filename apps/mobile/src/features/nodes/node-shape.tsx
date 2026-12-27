import { Card } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { XStack, YStack } from 'tamagui';

export function NodeShape() {
  return (
    <Card>
      <XStack gap="$3" items="center">
        <Skeleton width="$5" height="$5" />
        <YStack flex={1} minW={0}>
          <SkeletonText at={1} />
          <SkeletonText size="$2" at={1} />
        </YStack>
      </XStack>
      <SkeletonText size="$2" lines={4} />
      <XStack gap="$3" items="center">
        <YStack flex={1} minW={0} gap="$1">
          <SkeletonText size="$2" />
          <SkeletonText size="$2" lines={2} at={2} />
        </YStack>
        <SkeletonButton />
      </XStack>
    </Card>
  );
}
