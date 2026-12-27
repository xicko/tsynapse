import { SkeletonCard } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

const rows = [0, 1, 2];

export function ProjectsShape({ columns }: { readonly columns: number }) {
  return (
    <YStack gap="$3">
      <SkeletonHeading />
      {rows.map((row) => (
        <XStack key={row} gap="$3">
          {Array.from({ length: columns }, (_, column) => (
            <View key={column} flex={1} flexBasis={0}>
              <SkeletonCard lines={['$2', '$5', '$2', '$2', '$2', '$2']} />
            </View>
          ))}
        </XStack>
      ))}
    </YStack>
  );
}
