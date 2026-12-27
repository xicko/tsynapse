import { Group } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading, SkeletonRow } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

const rows = [0, 1, 2];

function ProjectShape() {
  return (
    <Group>
      <SkeletonRow>
        <YStack flex={1} minW={0} gap="$2" py="$1">
          <SkeletonText size="$2" />
          <SkeletonText size="$5" at={1} />
          <SkeletonText size="$2" lines={2} />
          <SkeletonText size="$2" at={3} />
        </YStack>
      </SkeletonRow>
      <SkeletonRow>
        <XStack flex={1} items="center" justify="space-between" minH="$6">
          <Skeleton width="$9" />
          <Skeleton width="$8" />
        </XStack>
      </SkeletonRow>
    </Group>
  );
}

export function ProjectsShape({ columns }: { readonly columns: number }) {
  return (
    <YStack gap="$3">
      <SkeletonHeading />
      {rows.map((row) => (
        <XStack key={row} gap="$3">
          {Array.from({ length: columns }, (_, column) => (
            <View key={column} flex={1} flexBasis={0}>
              <ProjectShape />
            </View>
          ))}
        </XStack>
      ))}
    </YStack>
  );
}
