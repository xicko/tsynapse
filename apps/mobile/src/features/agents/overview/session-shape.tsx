import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { XStack, YStack } from 'tamagui';

export function SessionShape() {
  return (
    <XStack items="center" gap="$2.5" minH="$bar" px="$2">
      <Skeleton width="$6" height="$6" rounded="$round" />
      <YStack flex={1} minW={0} gap="$0.5">
        <SkeletonText size="$3" />
        <SkeletonText size="$2" at={1} />
      </YStack>
    </XStack>
  );
}
