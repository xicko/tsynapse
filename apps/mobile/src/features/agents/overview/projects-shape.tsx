import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { SessionShape } from './session-shape';

const rows = [0, 1, 2, 3, 4];

export function ProjectsShape({ columns }: { readonly columns: number }) {
  return (
    <YStack gap="$1">
      <SkeletonHeading />
      {rows.map((row) => (
        <XStack key={row} gap="$3">
          {Array.from({ length: columns }, (_, column) => (
            <View key={column} flex={1} flexBasis={0}>
              <SessionShape />
            </View>
          ))}
        </XStack>
      ))}
    </YStack>
  );
}
