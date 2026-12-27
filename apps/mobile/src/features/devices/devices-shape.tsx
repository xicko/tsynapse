import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

const groups = [1, 3];

export function DevicesShape() {
  return (
    <YStack gap="$4">
      <XStack mt={-pageEdge} items="center" gap="$3">
        <View flex={1} px="$1">
          <SkeletonText size="$2" />
        </View>
        <SkeletonButton />
      </XStack>
      {groups.map((rows, group) => (
        <SkeletonGroup key={group} heading icon={40} end={24} rows={rows} />
      ))}
    </YStack>
  );
}
