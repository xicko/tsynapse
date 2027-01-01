import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { View, XStack, YStack } from 'tamagui';

export function SessionShape() {
  return (
    <YStack minH="$bar" px="$2" justify="center" gap="$0.5">
      <XStack items="center" gap="$2">
        <Skeleton width="$2" height="$2" rounded="$round" />
        <View flex={1}>
          <SkeletonText size="$3" />
        </View>
      </XStack>
      <View pl="$4">
        <SkeletonText size="$2" at={1} />
      </View>
    </YStack>
  );
}
