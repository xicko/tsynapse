import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack } from 'tamagui';

export function SentShape() {
  return (
    <>
      <XStack items="center" gap="$3" pb="$2">
        <View flex={1} px="$1">
          <SkeletonText size="$2" at={2} />
        </View>
        <SkeletonButton />
      </XStack>
      <SkeletonGroup heading icon={40} detail={2} />
    </>
  );
}
