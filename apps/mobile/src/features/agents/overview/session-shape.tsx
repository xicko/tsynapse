import { Card } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { XStack, YStack } from 'tamagui';

export function SessionShape() {
  return (
    <Card>
      <XStack items="center" gap="$3">
        <Skeleton width="$6" height="$6" rounded="$round" />
        <YStack flex={1} minW={0} gap="$2">
          <SkeletonText size="$2" />
          <SkeletonText size="$3" at={1} />
        </YStack>
      </XStack>
      <SkeletonText size="$2" at={2} />
      <SkeletonText size="$2" at={3} />
    </Card>
  );
}
